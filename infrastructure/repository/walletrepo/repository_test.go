package walletrepo_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/repository"
	"goproject/infrastructure/repository/walletrepo"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRows struct {
	items    [][]any
	cursor   int
	queryErr error
}

func (r *fakeRows) Next() bool {
	if r.queryErr != nil {
		return false
	}
	return r.cursor < len(r.items)
}

func (r *fakeRows) Scan(dest ...any) error {
	if r.queryErr != nil {
		return r.queryErr
	}
	row := r.items[r.cursor]
	r.cursor++
	for i, val := range row {
		if i >= len(dest) {
			break
		}
		if err := assignScanDest(dest[i], val); err != nil {
			return err
		}
	}
	return nil
}

func assignScanDest(dest any, val any) error {
	switch d := dest.(type) {
	case *string:
		*d = val.(string)
	case *time.Time:
		*d = val.(time.Time)
	case **time.Time:
		typed, _ := val.(*time.Time)
		*d = typed
	default:
		return fmt.Errorf("unsupported scan destination %T", dest)
	}
	return nil
}

func (r *fakeRows) Close() {}

func (r *fakeRows) Err() error {
	return r.queryErr
}

func (r *fakeRows) Values() ([]any, error) { return nil, nil }

func (r *fakeRows) RawValues() [][]byte { return nil }

func (r *fakeRows) Conn() *pgx.Conn { return nil }

func (r *fakeRows) CommandTag() pgconn.CommandTag { return pgconn.NewCommandTag("SELECT 1") }

func (r *fakeRows) FieldDescriptions() []pgconn.FieldDescription { return nil }

type fakePool struct {
	queryRowFn func(ctx context.Context, sql string, args ...any) pgx.Row
	queryFn    func(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (p fakePool) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return p.queryRowFn(ctx, sql, args...)
}

func (p fakePool) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return p.queryFn(ctx, sql, args...)
}

func walletRow(v entity.Voucher, dbNow time.Time) []any {
	return []any{
		v.ID, v.CampaignID, v.CampaignTitle, v.MerchantName,
		string(v.State), v.ClaimedAt, v.ExpiresAt, v.RedeemedAt,
		dbNow,
	}
}

func TestWalletRepositoryListByCustomer(t *testing.T) {
	dbNow := time.Date(2026, 11, 25, 12, 2, 12, 0, time.UTC)
	claimedAt := dbNow.Add(-2 * time.Minute)
	expiresAt := dbNow.Add(11 * time.Hour)

	first := entity.Voucher{ID: "V-5001", CampaignID: "C-1001", CampaignTitle: "Lunch Rush", MerchantName: "Pizza Palazzo", CustomerID: "U-2001", State: enum.VoucherStateActive, ClaimedAt: claimedAt, ExpiresAt: expiresAt}
	second := entity.Voucher{ID: "V-5002", CampaignID: "C-1001", CampaignTitle: "Lunch Rush", MerchantName: "Pizza Palazzo", CustomerID: "U-2001", State: enum.VoucherStateActive, ClaimedAt: claimedAt.Add(-time.Minute), ExpiresAt: expiresAt}
	third := entity.Voucher{ID: "V-5003", CampaignID: "C-1001", CampaignTitle: "Lunch Rush", MerchantName: "Pizza Palazzo", CustomerID: "U-2001", State: enum.VoucherStateActive, ClaimedAt: claimedAt.Add(-2 * time.Minute), ExpiresAt: expiresAt}

	tests := []struct {
		name             string
		filter           repository.WalletFilter
		pool             fakePool
		expectedIDs      []string
		expectNextCursor bool
		wantErr          bool
		expectedErr      error
	}{
		{
			name:   "success - returns page with db server time",
			filter: repository.WalletFilter{CustomerID: "U-2001", Limit: 20},
			pool: fakePool{queryFn: func(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
				assert.Contains(t, sql, "ORDER BY v.claimed_at DESC, v.id DESC")
				assert.Contains(t, sql, "clock_timestamp()")
				assert.NotContains(t, sql, "code_hash")
				return &fakeRows{items: [][]any{walletRow(first, dbNow)}}, nil
			}},
			expectedIDs:      []string{"V-5001"},
			expectNextCursor: false,
			wantErr:          false,
		},
		{
			name:   "success - next cursor built and page trimmed to limit",
			filter: repository.WalletFilter{CustomerID: "U-2001", Limit: 2},
			pool: fakePool{queryFn: func(_ context.Context, _ string, _ ...any) (pgx.Rows, error) {
				return &fakeRows{items: [][]any{walletRow(first, dbNow), walletRow(second, dbNow), walletRow(third, dbNow)}}, nil
			}},
			expectedIDs:      []string{"V-5001", "V-5002"},
			expectNextCursor: true,
			wantErr:          false,
		},
		{
			name:   "success - active status predicate applied",
			filter: repository.WalletFilter{CustomerID: "U-2001", Status: statusPtr(enum.VoucherStatusActive), Limit: 20},
			pool: fakePool{queryFn: func(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
				assert.Contains(t, sql, "v.state = 'ACTIVE' AND v.expires_at > clock_timestamp()")
				return &fakeRows{items: [][]any{walletRow(first, dbNow)}}, nil
			}},
			expectedIDs:      []string{"V-5001"},
			expectNextCursor: false,
			wantErr:          false,
		},
		{
			name:   "success - expired status predicate applied",
			filter: repository.WalletFilter{CustomerID: "U-2001", Status: statusPtr(enum.VoucherStatusExpired), Limit: 20},
			pool: fakePool{queryFn: func(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
				assert.Contains(t, sql, "v.state = 'ACTIVE' AND v.expires_at <= clock_timestamp()")
				return &fakeRows{}, nil
			}},
			expectedIDs:      []string{},
			expectNextCursor: false,
			wantErr:          false,
		},
		{
			name:   "success - redeemed status predicate applied",
			filter: repository.WalletFilter{CustomerID: "U-2001", Status: statusPtr(enum.VoucherStatusRedeemed), Limit: 20},
			pool: fakePool{queryFn: func(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
				assert.Contains(t, sql, "v.state = 'REDEEMED'")
				return &fakeRows{}, nil
			}},
			expectedIDs:      []string{},
			expectNextCursor: false,
			wantErr:          false,
		},
		{
			name:   "success - cursor filter appended",
			filter: repository.WalletFilter{CustomerID: "U-2001", Limit: 20, CursorTimestamp: &claimedAt, CursorID: "V-5000"},
			pool: fakePool{queryFn: func(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
				assert.Contains(t, sql, "(v.claimed_at, v.id) < ($2, $3)")
				return &fakeRows{}, nil
			}},
			expectedIDs:      []string{},
			expectNextCursor: false,
			wantErr:          false,
		},
		{
			name:   "error - query failure maps to internal",
			filter: repository.WalletFilter{CustomerID: "U-2001", Limit: 20},
			pool: fakePool{queryFn: func(_ context.Context, _ string, _ ...any) (pgx.Rows, error) {
				return nil, errors.New("db down")
			}},
			wantErr:     true,
			expectedErr: domainerr.ErrInternal,
		},
		{
			name:   "error - row scan failure maps to internal",
			filter: repository.WalletFilter{CustomerID: "U-2001", Limit: 20},
			pool: fakePool{queryFn: func(_ context.Context, _ string, _ ...any) (pgx.Rows, error) {
				return &fakeRows{queryErr: errors.New("scan broke")}, nil
			}},
			wantErr:     true,
			expectedErr: domainerr.ErrInternal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := walletrepo.WalletRepositoryPGSQL{Pool: tt.pool}

			res, err := repo.ListByCustomer(context.Background(), tt.filter)

			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
				return
			}

			require.NoError(t, err)
			gotIDs := make([]string, 0, len(res.Items))
			for _, item := range res.Items {
				gotIDs = append(gotIDs, item.ID)
			}
			assert.Equal(t, tt.expectedIDs, gotIDs)
			if len(tt.expectedIDs) > 0 {
				assert.False(t, res.ServerTime.IsZero())
			}
			if tt.expectNextCursor {
				require.NotNil(t, res.NextCursor)
			} else {
				assert.Nil(t, res.NextCursor)
			}
		})
	}
}

func statusPtr(status enum.VoucherStatus) *enum.VoucherStatus {
	return &status
}
