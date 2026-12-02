package claim_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"goproject/application/usecase/claim"
	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/repository"
)

type stubClaimRepo struct {
	execFn func(ctx context.Context, params repository.ClaimParams) (repository.ClaimExecutionResult, error)
}

func (s stubClaimRepo) ExecuteClaim(ctx context.Context, params repository.ClaimParams) (repository.ClaimExecutionResult, error) {
	return s.execFn(ctx, params)
}

func TestClaimVoucher(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 7, 0, time.FixedZone("WIB", 7*3600))
	exp := time.Date(2026, 11, 25, 23, 59, 0, 0, time.FixedZone("WIB", 7*3600))
	customerActor := &entity.Actor{UserID: "U-2001", Role: enum.RoleCustomer}
	cashierActor := &entity.Actor{UserID: "U-3001", Role: enum.RoleCashier}

	tests := []struct {
		name        string
		input       claim.Input
		repo        repository.ClaimRepository
		wantReplay  bool
		expectedErr error
		wantErr     bool
	}{
		{
			name: "success - new voucher claimed",
			input: claim.Input{
				Actor:          customerActor,
				CampaignID:     "C-1001",
				IdempotencyKey: "clm-rani-c1001-20261125-01",
				RequestID:      "req-claim-created",
			},
			repo: stubClaimRepo{
				execFn: func(_ context.Context, p repository.ClaimParams) (repository.ClaimExecutionResult, error) {
					if p.Fingerprint == "" || p.CustomerID != "U-2001" {
						t.Fatalf("unexpected params: %+v", p)
					}
					return repository.ClaimExecutionResult{
						Voucher: entity.Voucher{
							ID:            "V-5001",
							CampaignID:    "C-1001",
							CampaignTitle: "Lunch Rush - Pizza 50%",
							MerchantName:  "Pizza Palazzo",
							State:         enum.VoucherStateActive,
							ClaimedAt:     now,
							ExpiresAt:     exp,
						},
						Replayed:   false,
						ServerTime: now,
					}, nil
				},
			},
			wantReplay: false,
			wantErr:    false,
		},
		{
			name: "success - idempotent replay",
			input: claim.Input{
				Actor:          customerActor,
				CampaignID:     "C-1001",
				IdempotencyKey: "clm-rani-c1001-20261125-01",
				RequestID:      "req-claim-replayed",
			},
			repo: stubClaimRepo{
				execFn: func(_ context.Context, _ repository.ClaimParams) (repository.ClaimExecutionResult, error) {
					return repository.ClaimExecutionResult{
						Voucher: entity.Voucher{
							ID:            "V-5001",
							CampaignID:    "C-1001",
							CampaignTitle: "Lunch Rush - Pizza 50%",
							MerchantName:  "Pizza Palazzo",
							State:         enum.VoucherStateActive,
							ClaimedAt:     now,
							ExpiresAt:     exp,
						},
						Replayed:   true,
						ServerTime: now,
					}, nil
				},
			},
			wantReplay: true,
			wantErr:    false,
		},
		{
			name: "error - unauthenticated when actor nil",
			input: claim.Input{
				Actor:          nil,
				CampaignID:     "C-1001",
				IdempotencyKey: "clm-rani-c1001-20261125-01",
			},
			expectedErr: domainerr.ErrUnauthenticated,
			wantErr:     true,
		},
		{
			name: "error - forbidden when role is cashier",
			input: claim.Input{
				Actor:          cashierActor,
				CampaignID:     "C-1001",
				IdempotencyKey: "clm-rani-c1001-20261125-01",
			},
			expectedErr: domainerr.ErrForbidden,
			wantErr:     true,
		},
		{
			name: "error - idempotency key too short",
			input: claim.Input{
				Actor:          customerActor,
				CampaignID:     "C-1001",
				IdempotencyKey: "short-key",
			},
			expectedErr: domainerr.ErrRequestInvalid,
			wantErr:     true,
		},
		{
			name: "error - invalid campaign ID",
			input: claim.Input{
				Actor:          customerActor,
				CampaignID:     "",
				IdempotencyKey: "clm-rani-c1001-20261125-01",
			},
			expectedErr: domainerr.ErrRequestInvalid,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := claim.UseCase{ClaimRepository: tt.repo}
			got, err := uc.ClaimVoucher(context.Background(), tt.input)
			if tt.wantErr {
				if !errors.Is(err, tt.expectedErr) {
					t.Fatalf("expected %v, got %v", tt.expectedErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Replayed != tt.wantReplay || got.Voucher.Status != string(enum.VoucherStateActive) {
				t.Fatalf("unexpected output: %+v", got)
			}
		})
	}
}
