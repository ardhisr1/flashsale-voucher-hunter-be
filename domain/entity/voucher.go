package entity

import (
	"errors"
	"strings"
	"time"

	"goproject/domain/enum"
)

var (
	errInvalidVoucherID   = errors.New("voucher id is required")
	errInvalidCustomerID  = errors.New("customer id is required")
	errInvalidCodeHash    = errors.New("code hash must be 64 characters")
	errInvalidExpiryOrder = errors.New("expiresAt must be after claimedAt")
)

// Voucher represents a customer-owned entitlement issued from a campaign.
type Voucher struct {
	ID            string
	CampaignID    string
	CampaignTitle string
	MerchantName  string
	CustomerID    string
	CodeHash      string
	ProtectedCode []byte
	State         enum.VoucherState
	ClaimedAt     time.Time
	ExpiresAt     time.Time
	RedeemedAt    *time.Time
}

// NewClaimedVoucher constructs a newly issued ACTIVE voucher and validates invariants.
func NewClaimedVoucher(
	id string,
	campaignID string,
	campaignTitle string,
	merchantName string,
	customerID string,
	codeHash string,
	protectedCode []byte,
	claimedAt time.Time,
	expiresAt time.Time,
) (Voucher, error) {
	if strings.TrimSpace(id) == "" {
		return Voucher{}, errInvalidVoucherID
	}
	if strings.TrimSpace(customerID) == "" {
		return Voucher{}, errInvalidCustomerID
	}
	if len(codeHash) != 64 {
		return Voucher{}, errInvalidCodeHash
	}
	if !expiresAt.After(claimedAt) {
		return Voucher{}, errInvalidExpiryOrder
	}
	return Voucher{
		ID:            id,
		CampaignID:    campaignID,
		CampaignTitle: campaignTitle,
		MerchantName:  merchantName,
		CustomerID:    customerID,
		CodeHash:      codeHash,
		ProtectedCode: protectedCode,
		State:         enum.VoucherStateActive,
		ClaimedAt:     claimedAt,
		ExpiresAt:     expiresAt,
		RedeemedAt:    nil,
	}, nil
}

// EffectiveStatus computes the effective entitlement state against the given
// server time. REDEEMED stays REDEEMED past expiry (VL04); EXPIRED is derived
// from the exclusive expiry and never persisted (VL03).
func (v Voucher) EffectiveStatus(now time.Time) enum.VoucherStatus {
	if v.State == enum.VoucherStateRedeemed {
		return enum.VoucherStatusRedeemed
	}
	if !now.Before(v.ExpiresAt) {
		return enum.VoucherStatusExpired
	}
	return enum.VoucherStatusActive
}
