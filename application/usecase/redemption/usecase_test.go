package redemption_test

import (
	"context"
	"testing"
	"time"

	"goproject/application/usecase/redemption"
	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/repository"
	"goproject/pkg/vouchercode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const devHMACKey = "dev-flash-voucher-hmac-key"

type stubRedemptionRepo struct {
	validateFn func(ctx context.Context, params repository.ValidationParams) (repository.ValidationResult, error)
	redeemFn   func(ctx context.Context, params repository.RedeemParams) (repository.RedemptionExecutionResult, error)
}

func (s stubRedemptionRepo) ExecuteValidation(ctx context.Context, params repository.ValidationParams) (repository.ValidationResult, error) {
	return s.validateFn(ctx, params)
}

func (s stubRedemptionRepo) ExecuteRedemption(ctx context.Context, params repository.RedeemParams) (repository.RedemptionExecutionResult, error) {
	return s.redeemFn(ctx, params)
}

var (
	cashierActor  = &entity.Actor{UserID: "U-3001", Role: enum.RoleCashier}
	customerActor = &entity.Actor{UserID: "U-2001", Role: enum.RoleCustomer}
)

func newUseCase(repo repository.VoucherRedemptionRepository) redemption.UseCase {
	hasher, err := vouchercode.NewHasher([]byte(devHMACKey))
	if err != nil {
		panic(err)
	}
	return redemption.UseCase{
		RedemptionRepository: repo,
		Hasher:               hasher,
	}
}

func TestValidateVoucher(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 40, 50, 0, time.FixedZone("WIB", 7*3600))

	tests := []struct {
		name        string
		input       redemption.ValidateInput
		repo        repository.VoucherRedemptionRepository
		wantErr     bool
		expectedErr error
	}{
		{
			name:        "error - unauthenticated",
			input:       redemption.ValidateInput{Code: "PZ-LR50-8F3K-2Q9X", OutletID: "O-0101"},
			wantErr:     true,
			expectedErr: domainerr.ErrUnauthenticated,
		},
		{
			name:        "error - customer role forbidden",
			input:       redemption.ValidateInput{Actor: customerActor, Code: "PZ-LR50-8F3K-2Q9X", OutletID: "O-0101"},
			wantErr:     true,
			expectedErr: domainerr.ErrForbidden,
		},
		{
			name:        "error - code too short",
			input:       redemption.ValidateInput{Actor: cashierActor, Code: "SHORT-1", OutletID: "O-0101"},
			wantErr:     true,
			expectedErr: domainerr.ErrRequestInvalid,
		},
		{
			name:        "error - missing outlet",
			input:       redemption.ValidateInput{Actor: cashierActor, Code: "PZ-LR50-8F3K-2Q9X"},
			wantErr:     true,
			expectedErr: domainerr.ErrRequestInvalid,
		},
		{
			name:  "error - repository domain error propagates",
			input: redemption.ValidateInput{Actor: cashierActor, Code: "PZ-LR50-8F3K-2Q9X", OutletID: "O-0101"},
			repo: stubRedemptionRepo{validateFn: func(_ context.Context, _ repository.ValidationParams) (repository.ValidationResult, error) {
				return repository.ValidationResult{}, domainerr.ErrForbidden
			}},
			wantErr:     true,
			expectedErr: domainerr.ErrForbidden,
		},
		{
			name:  "success - ineligible unknown code returns completed validation",
			input: redemption.ValidateInput{Actor: cashierActor, Code: "PZ-LR50-8F3K-2Q9X", OutletID: "O-0101", RequestID: "req-validate"},
			repo: stubRedemptionRepo{validateFn: func(_ context.Context, params repository.ValidationParams) (repository.ValidationResult, error) {
				if params.CodeHash == "" || len(params.CodeHash) != 64 {
					t.Fatalf("expected 64-char code hash, got %q", params.CodeHash)
				}
				if params.OutletID != "O-0101" || params.StaffID != "U-3001" {
					t.Fatalf("unexpected params: %+v", params)
				}
				return repository.ValidationResult{Eligible: false, Reason: "INVALID_CODE", ValidatedAt: now}, nil
			}},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := newUseCase(tt.repo)

			out, err := useCase.ValidateVoucher(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
				return
			}

			require.NoError(t, err)
			assert.False(t, out.Eligible)
			assert.Equal(t, "INVALID_CODE", out.Reason)
			assert.Nil(t, out.Voucher)
			assert.Nil(t, out.MinTransactionIDR)
		})
	}
}

func TestValidateVoucherEligible(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 40, 50, 0, time.FixedZone("WIB", 7*3600))
	expiresAt := now.Add(11 * time.Hour)
	claimedAt := now.Add(-40 * time.Minute)
	minTx := int64(100000)

	voucher := entity.Voucher{
		ID: "V-5001", CampaignID: "C-1001", CampaignTitle: "Lunch Rush", MerchantName: "Pizza Palazzo",
		CustomerID: "U-2001", State: enum.VoucherStateActive, ClaimedAt: claimedAt, ExpiresAt: expiresAt,
	}

	useCase := newUseCase(stubRedemptionRepo{
		validateFn: func(_ context.Context, _ repository.ValidationParams) (repository.ValidationResult, error) {
			return repository.ValidationResult{
				Eligible:          true,
				Reason:            "VALID",
				Voucher:           &voucher,
				MinTransactionIDR: &minTx,
				ValidatedAt:       now,
			}, nil
		},
	})

	out, err := useCase.ValidateVoucher(context.Background(), redemption.ValidateInput{
		Actor: cashierActor, Code: "pz-lr50-8f3k-2q9x", OutletID: "O-0101", RequestID: "req-validate-valid",
	})

	require.NoError(t, err)
	assert.True(t, out.Eligible)
	assert.Equal(t, "VALID", out.Reason)
	require.NotNil(t, out.Voucher)
	assert.Equal(t, "V-5001", out.Voucher.ID)
	assert.Equal(t, "ACTIVE", out.Voucher.Status)
	require.NotNil(t, out.MinTransactionIDR)
	assert.Equal(t, minTx, *out.MinTransactionIDR)
}

func TestRedeemVoucher(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 41, 3, 0, time.FixedZone("WIB", 7*3600))
	successResult := repository.RedemptionExecutionResult{
		Redemption: entity.Redemption{
			ID: "R-7001", VoucherID: "V-5001", StaffID: "U-3001", OutletID: "O-0101",
			BillAmountIDR: 128000, RedeemedAt: now,
		},
		Replayed:   false,
		ServerTime: now,
	}

	tests := []struct {
		name        string
		input       redemption.RedeemInput
		repo        repository.VoucherRedemptionRepository
		wantErr     bool
		expectedErr error
	}{
		{
			name:        "error - unauthenticated",
			input:       redemption.RedeemInput{VoucherID: "V-5001", OutletID: "O-0101", BillAmountIDR: 128000, IdempotencyKey: "rdm-dewi-v5001-20261125-01"},
			wantErr:     true,
			expectedErr: domainerr.ErrUnauthenticated,
		},
		{
			name:        "error - customer cannot redeem (MR01)",
			input:       redemption.RedeemInput{Actor: customerActor, VoucherID: "V-5001", OutletID: "O-0101", BillAmountIDR: 128000, IdempotencyKey: "rdm-dewi-v5001-20261125-01"},
			wantErr:     true,
			expectedErr: domainerr.ErrForbidden,
		},
		{
			name:        "error - missing voucher id",
			input:       redemption.RedeemInput{Actor: cashierActor, OutletID: "O-0101", BillAmountIDR: 128000, IdempotencyKey: "rdm-dewi-v5001-20261125-01"},
			wantErr:     true,
			expectedErr: domainerr.ErrRequestInvalid,
		},
		{
			name:        "error - idempotency key too short",
			input:       redemption.RedeemInput{Actor: cashierActor, VoucherID: "V-5001", OutletID: "O-0101", BillAmountIDR: 128000, IdempotencyKey: "short-key"},
			wantErr:     true,
			expectedErr: domainerr.ErrRequestInvalid,
		},
		{
			name:        "error - negative bill amount",
			input:       redemption.RedeemInput{Actor: cashierActor, VoucherID: "V-5001", OutletID: "O-0101", BillAmountIDR: -1, IdempotencyKey: "rdm-dewi-v5001-20261125-01"},
			wantErr:     true,
			expectedErr: domainerr.ErrRequestInvalid,
		},
		{
			name:  "success - passes fingerprint and params to repository",
			input: redemption.RedeemInput{Actor: cashierActor, VoucherID: "V-5001", OutletID: "O-0101", BillAmountIDR: 128000, IdempotencyKey: "rdm-dewi-v5001-20261125-01", RequestID: "req-redeemed"},
			repo: stubRedemptionRepo{redeemFn: func(_ context.Context, params repository.RedeemParams) (repository.RedemptionExecutionResult, error) {
				if params.VoucherID != "V-5001" || params.OutletID != "O-0101" || params.StaffID != "U-3001" {
					t.Fatalf("unexpected params: %+v", params)
				}
				if params.BillAmountIDR != 128000 || params.Fingerprint == "" {
					t.Fatalf("unexpected params: %+v", params)
				}
				return successResult, nil
			}},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := newUseCase(tt.repo)

			out, err := useCase.RedeemVoucher(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
				return
			}

			require.NoError(t, err)
			assert.False(t, out.Replayed)
			assert.Equal(t, "R-7001", out.Redemption.ID)
			assert.Equal(t, "V-5001", out.Redemption.VoucherID)
			assert.Equal(t, int64(128000), out.Redemption.BillAmountIDR)
		})
	}
}

func TestRedeemVoucherReplay(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 41, 3, 0, time.FixedZone("WIB", 7*3600))

	useCase := newUseCase(stubRedemptionRepo{
		redeemFn: func(_ context.Context, _ repository.RedeemParams) (repository.RedemptionExecutionResult, error) {
			return repository.RedemptionExecutionResult{
				Redemption: entity.Redemption{
					ID: "R-7001", VoucherID: "V-5001", StaffID: "U-3001", OutletID: "O-0101",
					BillAmountIDR: 128000, RedeemedAt: now,
				},
				Replayed:   true,
				ServerTime: now,
			}, nil
		},
	})

	out, err := useCase.RedeemVoucher(context.Background(), redemption.RedeemInput{
		Actor: cashierActor, VoucherID: "V-5001", OutletID: "O-0101", BillAmountIDR: 128000,
		IdempotencyKey: "rdm-dewi-v5001-20261125-01",
	})

	require.NoError(t, err)
	assert.True(t, out.Replayed)
	assert.Equal(t, "R-7001", out.Redemption.ID)
}

func TestRedeemVoucherBillBoundary(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 41, 3, 0, time.FixedZone("WIB", 7*3600))

	tests := []struct {
		name    string
		bill    int64
		wantErr bool
	}{
		{name: "success - zero bill passes schema range", bill: 0, wantErr: false},
		{name: "success - max bill passes schema range", bill: 1000000000000, wantErr: false},
		{name: "error - bill above maximum", bill: 1000000000001, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := newUseCase(stubRedemptionRepo{
				redeemFn: func(_ context.Context, params repository.RedeemParams) (repository.RedemptionExecutionResult, error) {
					return repository.RedemptionExecutionResult{
						Redemption: entity.Redemption{ID: "R-1", VoucherID: "V-5001", StaffID: "U-3001", OutletID: "O-0101", BillAmountIDR: params.BillAmountIDR, RedeemedAt: now},
						ServerTime: now,
					}, nil
				},
			})

			_, err := useCase.RedeemVoucher(context.Background(), redemption.RedeemInput{
				Actor: cashierActor, VoucherID: "V-5001", OutletID: "O-0101", BillAmountIDR: tt.bill,
				IdempotencyKey: "rdm-dewi-v5001-20261125-01",
			})

			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, domainerr.ErrRequestInvalid)
				return
			}
			require.NoError(t, err)
		})
	}
}
