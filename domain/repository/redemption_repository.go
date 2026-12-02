package repository

import (
	"context"
	"time"

	"goproject/domain/entity"
	"goproject/pkg/errs"
)

var (
	ErrVoucherNotFound  = errs.ErrResourceNotFound
	ErrFetchVoucher     = errs.CodeError{Value: "FAILED_FETCH_VOUCHER", Type: errs.Technical}
	ErrOutletNotFound   = errs.ErrResourceNotFound
	ErrFetchOutlet      = errs.CodeError{Value: "FAILED_FETCH_OUTLET", Type: errs.Technical}
	ErrInsertRedemption = errs.CodeError{Value: "FAILED_INSERT_REDEMPTION", Type: errs.Technical}
	ErrMarkRedeemed     = errs.CodeError{Value: "FAILED_MARK_VOUCHER_REDEEMED", Type: errs.Technical}
	ErrInsertActivity   = errs.CodeError{Value: "FAILED_INSERT_ACTIVITY", Type: errs.Technical}
)

// StaffAccessRepository defines outlet scope checks for merchant staff (MV02).
type StaffAccessRepository interface {
	// FindOutletForStaff resolves the outlet and enforces staff membership scope.
	// Returns an error wrapping ErrOutletNotFound when the outlet is unknown, and
	// an error wrapping errs.ErrForbidden when the staff has no access to it.
	FindOutletForStaff(ctx context.Context, userID, outletID string) (*entity.Outlet, error)
}

// VoucherLookupRepository defines code-based voucher lookups for validation (RD01).
type VoucherLookupRepository interface {
	// FindByCodeHash resolves a voucher with its campaign context by HMAC code hash.
	// Returns an error wrapping ErrVoucherNotFound when the hash is unknown.
	FindByCodeHash(ctx context.Context, codeHash string) (*entity.Voucher, *entity.Campaign, error)
	// IsOutletParticipating reports whether the outlet honours the campaign.
	IsOutletParticipating(ctx context.Context, campaignID, outletID string) (bool, error)
}

// VoucherTxRepository defines transactional voucher reads and writes for redemption.
type VoucherTxRepository interface {
	// FindByIDForUpdate locks the voucher row FOR UPDATE and returns it with its
	// campaign context plus the database clock_timestamp read after the lock (MR07).
	// Returns an error wrapping ErrVoucherNotFound when the voucher is unknown.
	FindByIDForUpdate(ctx context.Context, voucherID string) (*entity.Voucher, *entity.Campaign, time.Time, error)
	// MarkRedeemed transitions the voucher to REDEEMED at the given commit time.
	MarkRedeemed(ctx context.Context, voucherID string, redeemedAt time.Time) error
}

// RedemptionWriteRepository defines persistence of successful redemptions.
type RedemptionWriteRepository interface {
	// Insert stores a redemption; the UNIQUE(voucher_id) constraint backstops
	// the at-most-one-success invariant (MR10).
	Insert(ctx context.Context, redemption *entity.Redemption) error
}

// ActivityWriteRepository defines persistence of merchant-side attempt records.
type ActivityWriteRepository interface {
	// Insert records a validation or redemption attempt outcome (MV07, MR16).
	Insert(ctx context.Context, activity *entity.Activity) error
}

// TxManager defines the transaction boundary for the redemption flow.
// Implementations inject the transaction into ctx so repository calls
// and the idempotency store join the same transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
