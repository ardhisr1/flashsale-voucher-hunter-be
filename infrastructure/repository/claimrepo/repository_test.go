package claimrepo_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/enum"
	"goproject/domain/repository"
	"goproject/infrastructure/repository/claimrepo"
	"goproject/pkg/vouchercode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type fakeRow struct {
	scanFn func(dest ...any) error
}

func (r fakeRow) Scan(dest ...any) error {
	return r.scanFn(dest...)
}

type fakeTx struct {
	pgx.Tx
	execFn     func(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	queryRowFn func(ctx context.Context, sql string, args ...any) pgx.Row
	committed  bool
}

func (t *fakeTx) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	if t.execFn != nil {
		return t.execFn(ctx, sql, arguments...)
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (t *fakeTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return t.queryRowFn(ctx, sql, args...)
}

func (t *fakeTx) Commit(_ context.Context) error {
	t.committed = true
	return nil
}

func (t *fakeTx) Rollback(_ context.Context) error {
	return nil
}

type fakePool struct {
	tx *fakeTx
}

func (p fakePool) Begin(_ context.Context) (pgx.Tx, error) {
	return p.tx, nil
}

func TestClaimRepositoryExecuteClaim(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 5, 0, 0, time.UTC)
	hasher, err := vouchercode.NewHasher([]byte(vouchercode.DefaultDevHMACKey))
	if err != nil {
		t.Fatalf("unexpected hasher error: %v", err)
	}

	params := repository.ClaimParams{
		CampaignID:     "C-1001",
		CustomerID:     "U-2005",
		IdempotencyKey: "clm-u2005-c1001-test-0001",
		Fingerprint:    "fp-1",
		RequestID:      "req-1",
	}

	tests := []struct {
		name        string
		setupTx     func() *fakeTx
		wantCommit  bool
		expectedErr error
	}{
		{
			name: "success - issues voucher and commits",
			setupTx: func() *fakeTx {
				return &fakeTx{
					queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
						switch {
						case strings.Contains(sql, "INSERT INTO idempotencies"):
							return fakeRow{scanFn: func(dest ...any) error {
								*(dest[0].(*string)) = "IDM-1"
								return nil
							}}
						case strings.Contains(sql, "FOR UPDATE OF c"):
							return fakeRow{scanFn: func(dest ...any) error {
								lim := 1
								*(dest[0].(*string)) = "C-1001"
								*(dest[1].(*string)) = "M-01"
								*(dest[2].(*string)) = "Pizza Palazzo"
								*(dest[3].(*string)) = "Lunch Rush"
								*(dest[4].(*int)) = 100
								*(dest[5].(*int)) = 4
								*(dest[6].(*time.Time)) = now.Add(-10 * time.Minute)
								*(dest[7].(*time.Time)) = now.Add(10 * time.Minute)
								*(dest[8].(*time.Time)) = now.Add(10 * time.Hour)
								*(dest[9].(*string)) = "PUBLISHED"
								*(dest[10].(**int)) = &lim
								*(dest[11].(*time.Time)) = now
								return nil
							}}
						default:
							return fakeRow{scanFn: func(dest ...any) error {
								*(dest[0].(*int)) = 0
								return nil
							}}
						}
					},
				}
			},
			wantCommit: true,
		},
		{
			name: "error - sold out persists rejection and returns ErrSoldOut",
			setupTx: func() *fakeTx {
				return &fakeTx{
					queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
						switch {
						case strings.Contains(sql, "INSERT INTO idempotencies"):
							return fakeRow{scanFn: func(dest ...any) error {
								*(dest[0].(*string)) = "IDM-1"
								return nil
							}}
						case strings.Contains(sql, "FOR UPDATE OF c"):
							return fakeRow{scanFn: func(dest ...any) error {
								lim := 1
								*(dest[0].(*string)) = "C-1001"
								*(dest[1].(*string)) = "M-01"
								*(dest[2].(*string)) = "Pizza Palazzo"
								*(dest[3].(*string)) = "Lunch Rush"
								*(dest[4].(*int)) = 100
								*(dest[5].(*int)) = 100
								*(dest[6].(*time.Time)) = now.Add(-10 * time.Minute)
								*(dest[7].(*time.Time)) = now.Add(10 * time.Minute)
								*(dest[8].(*time.Time)) = now.Add(10 * time.Hour)
								*(dest[9].(*string)) = "PUBLISHED"
								*(dest[10].(**int)) = &lim
								*(dest[11].(*time.Time)) = now
								return nil
							}}
						default:
							return fakeRow{scanFn: func(dest ...any) error {
								*(dest[0].(*int)) = 0
								return nil
							}}
						}
					},
				}
			},
			wantCommit:  true,
			expectedErr: domainerr.ErrSoldOut,
		},
		{
			name: "error - campaign not found",
			setupTx: func() *fakeTx {
				return &fakeTx{
					queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
						if strings.Contains(sql, "INSERT INTO idempotencies") {
							return fakeRow{scanFn: func(dest ...any) error {
								*(dest[0].(*string)) = "IDM-1"
								return nil
							}}
						}
						return fakeRow{scanFn: func(_ ...any) error { return pgx.ErrNoRows }}
					},
				}
			},
			wantCommit:  false,
			expectedErr: domainerr.ErrResourceNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := tt.setupTx()
			repo := claimrepo.ClaimRepositoryPGSQL{
				Pool:   fakePool{tx: tx},
				Hasher: hasher,
			}

			res, err := repo.ExecuteClaim(context.Background(), params)
			if tx.committed != tt.wantCommit {
				t.Fatalf("expected committed=%v, got %v", tt.wantCommit, tx.committed)
			}
			if tt.expectedErr != nil {
				if !errors.Is(err, tt.expectedErr) {
					t.Fatalf("expected %v, got %v", tt.expectedErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Replayed || res.Voucher.State != enum.VoucherStateActive || len(res.Voucher.CodeHash) != 64 {
				t.Fatalf("unexpected claim result: %+v", res)
			}
		})
	}
}
