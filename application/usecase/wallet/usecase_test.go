package wallet_test

import (
	"context"
	"testing"
	"time"

	"goproject/application/usecase/wallet"
	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/repository"
	"goproject/pkg/pagination"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubWalletRepo struct {
	listFn func(ctx context.Context, filter repository.WalletFilter) (repository.WalletListResult, error)
}

func (s stubWalletRepo) ListByCustomer(ctx context.Context, filter repository.WalletFilter) (repository.WalletListResult, error) {
	return s.listFn(ctx, filter)
}

var (
	customerActor = &entity.Actor{UserID: "U-2001", Role: enum.RoleCustomer}
	cashierActor  = &entity.Actor{UserID: "U-3001", Role: enum.RoleCashier}
)

func TestListMyVouchers(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 2, 12, 0, time.FixedZone("WIB", 7*3600))
	expiresAt := now.Add(11 * time.Hour)
	claimedAt := now.Add(-2 * time.Minute)

	activeVoucher := entity.Voucher{
		ID: "V-5001", CampaignID: "C-1001", CampaignTitle: "Lunch Rush", MerchantName: "Pizza Palazzo",
		CustomerID: "U-2001", State: enum.VoucherStateActive, ClaimedAt: claimedAt, ExpiresAt: expiresAt,
	}

	tests := []struct {
		name        string
		query       wallet.ListQuery
		repo        repository.WalletRepository
		expectedErr error
		wantErr     bool
	}{
		{
			name:        "error - unauthenticated",
			query:       wallet.ListQuery{},
			repo:        stubWalletRepo{},
			wantErr:     true,
			expectedErr: domainerr.ErrUnauthenticated,
		},
		{
			name:        "error - non-customer role forbidden",
			query:       wallet.ListQuery{Actor: cashierActor},
			repo:        stubWalletRepo{},
			wantErr:     true,
			expectedErr: domainerr.ErrForbidden,
		},
		{
			name:        "error - limit below minimum",
			query:       wallet.ListQuery{Actor: customerActor, HasLimit: true, Limit: 0},
			repo:        stubWalletRepo{},
			wantErr:     true,
			expectedErr: domainerr.ErrRequestInvalid,
		},
		{
			name:        "error - limit above maximum",
			query:       wallet.ListQuery{Actor: customerActor, HasLimit: true, Limit: 101},
			repo:        stubWalletRepo{},
			wantErr:     true,
			expectedErr: domainerr.ErrRequestInvalid,
		},
		{
			name:        "error - unknown status filter",
			query:       wallet.ListQuery{Actor: customerActor, Status: "PENDING"},
			repo:        stubWalletRepo{},
			wantErr:     true,
			expectedErr: domainerr.ErrRequestInvalid,
		},
		{
			name:        "error - malformed cursor",
			query:       wallet.ListQuery{Actor: customerActor, Cursor: "!!!"},
			repo:        stubWalletRepo{},
			wantErr:     true,
			expectedErr: domainerr.ErrRequestInvalid,
		},
		{
			name:  "success - applies default limit and effective status",
			query: wallet.ListQuery{Actor: customerActor},
			repo: stubWalletRepo{
				listFn: func(_ context.Context, filter repository.WalletFilter) (repository.WalletListResult, error) {
					if filter.CustomerID != "U-2001" || filter.Limit != 20 {
						t.Fatalf("unexpected filter: %+v", filter)
					}
					return repository.WalletListResult{
						Items:      []entity.Voucher{activeVoucher},
						NextCursor: nil,
						ServerTime: now,
					}, nil
				},
			},
			wantErr: false,
		},
		{
			name:  "success - forwards parsed status and cursor",
			query: wallet.ListQuery{Actor: customerActor, Status: "ACTIVE", Cursor: mustEncodeCursor(t, claimedAt, "V-5000")},
			repo: stubWalletRepo{
				listFn: func(_ context.Context, filter repository.WalletFilter) (repository.WalletListResult, error) {
					if filter.Status == nil || *filter.Status != enum.VoucherStatusActive {
						t.Fatalf("expected ACTIVE status filter, got %+v", filter.Status)
					}
					if filter.CursorID != "V-5000" || filter.CursorTimestamp == nil {
						t.Fatalf("expected cursor forwarding, got %+v", filter)
					}
					return repository.WalletListResult{Items: []entity.Voucher{activeVoucher}, ServerTime: now}, nil
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := wallet.UseCase{WalletRepository: tt.repo}

			out, err := useCase.ListMyVouchers(context.Background(), tt.query)

			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
				return
			}

			require.NoError(t, err)
			require.Len(t, out.Items, 1)
			assert.Equal(t, "V-5001", out.Items[0].ID)
			assert.Equal(t, "ACTIVE", out.Items[0].Status)
			assert.Nil(t, out.Items[0].RedeemedAt)
			assert.Nil(t, out.NextCursor)
		})
	}
}

func mustEncodeCursor(t *testing.T, ts time.Time, id string) string {
	t.Helper()
	token, err := pagination.EncodeCursor(pagination.Cursor{Timestamp: ts, ID: id})
	require.NoError(t, err)
	return token
}

func TestListMyVouchersRedeemedPastExpiry(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	expiresAt := now.Add(-12 * time.Hour)
	claimedAt := expiresAt.Add(-6 * time.Hour)
	redeemedAt := claimedAt.Add(time.Hour)

	redeemedVoucher := entity.Voucher{
		ID: "V-5002", CampaignID: "C-1001", CampaignTitle: "Lunch Rush", MerchantName: "Pizza Palazzo",
		CustomerID: "U-2002", State: enum.VoucherStateRedeemed,
		ClaimedAt: claimedAt, ExpiresAt: expiresAt, RedeemedAt: &redeemedAt,
	}

	useCase := wallet.UseCase{WalletRepository: stubWalletRepo{
		listFn: func(_ context.Context, _ repository.WalletFilter) (repository.WalletListResult, error) {
			return repository.WalletListResult{Items: []entity.Voucher{redeemedVoucher}, ServerTime: now}, nil
		},
	}}

	out, err := useCase.ListMyVouchers(context.Background(), wallet.ListQuery{Actor: customerActor})
	require.NoError(t, err)
	require.Len(t, out.Items, 1)
	assert.Equal(t, "REDEEMED", out.Items[0].Status)
	require.NotNil(t, out.Items[0].RedeemedAt)
}
