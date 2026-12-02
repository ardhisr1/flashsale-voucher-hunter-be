package repository

import (
	"context"
	"time"

	"goproject/domain/entity"
)

// ValidationParams carries the validated inputs for a merchant validation lookup.
type ValidationParams struct {
	CodeHash  string
	OutletID  string
	StaffID   string
	RequestID string
}

// ValidationResult is the scoped eligibility snapshot returned to the cashier.
// Voucher and minimum transaction stay nil for every non-eligible reason except VALID,
// so customer data never leaks across merchants (MV05).
type ValidationResult struct {
	Eligible          bool
	Reason            string
	Voucher           *entity.Voucher
	MinTransactionIDR *int64
	ValidatedAt       time.Time
}

// RedeemParams carries the validated inputs for executing an idempotent redemption.
type RedeemParams struct {
	VoucherID      string
	OutletID       string
	StaffID        string
	BillAmountIDR  int64
	IdempotencyKey string
	Fingerprint    string
	RequestID      string
}

// RedemptionExecutionResult describes the committed outcome of a redemption attempt.
type RedemptionExecutionResult struct {
	Redemption entity.Redemption
	Replayed   bool
	ServerTime time.Time
}

// StaffScopeRepository defines outlet scope checks for merchant staff (MV02).
// Returns domainerr.ErrResourceNotFound for unknown outlets and
// domainerr.ErrForbidden when the staff has no access to the outlet.
type StaffScopeRepository interface {
	FindOutletForStaff(ctx context.Context, userID, outletID string) (entity.Outlet, error)
}

// VoucherRedemptionRepository defines the atomic transactional validation
// and redemption operations for the merchant terminal flow.
type VoucherRedemptionRepository interface {
	// ExecuteValidation performs the code-hash lookup, eligibility evaluation and
	// activity recording without changing voucher state (MV07).
	// Returns domainerr.ErrResourceNotFound when the outlet context is unknown.
	ExecuteValidation(ctx context.Context, params ValidationParams) (ValidationResult, error)
	// ExecuteRedemption runs the idempotency reservation, voucher row lock,
	// eligibility recheck and redemption commit inside one transaction (MR07-MR11).
	// Rejections surface as domainerr sentinels: ErrVoucherExpired, ErrAlreadyRedeemed,
	// ErrBelowMinimum, ErrForbidden (scope), ErrIdempotencyConflict, ErrRequestInProgress.
	ExecuteRedemption(ctx context.Context, params RedeemParams) (RedemptionExecutionResult, error)
}
