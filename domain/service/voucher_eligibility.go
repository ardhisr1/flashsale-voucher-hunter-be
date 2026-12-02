package service

import (
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
)

// EvaluateValidation determines the scoped validation outcome for a scanned code.
// The merchant/participation check runs first so foreign vouchers never leak
// customer data (MV05); bill amount is intentionally not evaluated here (MV06).
func EvaluateValidation(v entity.Voucher, campaign entity.Campaign, outlet entity.Outlet, participating bool, now time.Time) enum.ValidationReason {
	if outlet.MerchantID != campaign.MerchantID || !participating {
		return enum.ValidationReasonNotHonoured
	}
	if v.State == enum.VoucherStateRedeemed {
		return enum.ValidationReasonAlreadyRedeemed
	}
	if !now.Before(v.ExpiresAt) {
		return enum.ValidationReasonExpired
	}
	return enum.ValidationReasonValid
}

// EvaluateRedemptionEligibility re-checks every redemption requirement against the
// locked voucher and the authoritative database time (MR07).
// The minimum transaction boundary is inclusive: bill equal to the minimum passes.
func EvaluateRedemptionEligibility(
	v entity.Voucher,
	campaign entity.Campaign,
	outlet entity.Outlet,
	participating bool,
	billAmountIDR int64,
	now time.Time,
) error {
	if outlet.MerchantID != campaign.MerchantID || !participating {
		return domainerr.ErrForbidden
	}
	if v.State == enum.VoucherStateRedeemed {
		return domainerr.ErrAlreadyRedeemed
	}
	if !now.Before(v.ExpiresAt) {
		return domainerr.ErrVoucherExpired
	}
	if billAmountIDR < campaign.MinTransactionIDR {
		return domainerr.ErrBelowMinimum
	}
	return nil
}
