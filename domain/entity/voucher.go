package entity

import (
	"time"

	"goproject/domain/enum"
)

// Voucher is an issued customer entitlement. The secret/protected code fields are
// intentionally excluded: no listing or validation response may expose them (VL09).
type Voucher struct {
	ID         string
	CampaignID string
	CustomerID string
	State      enum.VoucherState
	ClaimedAt  time.Time
	ExpiresAt  time.Time
	RedeemedAt *time.Time
}

// VoucherView is the contract-shaped projection returned by the wallet listing
// and the merchant validation result.
type VoucherView struct {
	ID            string
	CampaignID    string
	CampaignTitle string
	MerchantName  string
	Status        enum.VoucherStatus
	ClaimedAt     time.Time
	ExpiresAt     time.Time
	RedeemedAt    *time.Time
}

// EffectiveStatus computes the effective entitlement state against the given server time.
// REDEEMED stays REDEEMED past expiry (VL04); EXPIRED is derived, never stored (VL03).
func (v Voucher) EffectiveStatus(now time.Time) enum.VoucherStatus {
	if v.State == enum.VoucherStateRedeemed {
		return enum.VoucherStatusRedeemed
	}
	if !now.Before(v.ExpiresAt) {
		return enum.VoucherStatusExpired
	}
	return enum.VoucherStatusActive
}

// View projects the voucher into the contract shape with campaign and merchant context.
func (v Voucher) View(campaignTitle, merchantName string, now time.Time) VoucherView {
	return VoucherView{
		ID:            v.ID,
		CampaignID:    v.CampaignID,
		CampaignTitle: campaignTitle,
		MerchantName:  merchantName,
		Status:        v.EffectiveStatus(now),
		ClaimedAt:     v.ClaimedAt,
		ExpiresAt:     v.ExpiresAt,
		RedeemedAt:    v.RedeemedAt,
	}
}
