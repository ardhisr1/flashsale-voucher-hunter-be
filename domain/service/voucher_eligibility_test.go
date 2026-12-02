package service_test

import (
	"testing"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	pizzaOutlet = entity.Outlet{ID: "O-0101", MerchantID: "M-01", MerchantName: "Pizza Palazzo", Name: "Senayan City"}
	kopiOutlet  = entity.Outlet{ID: "O-0201", MerchantID: "M-02", MerchantName: "Kopi Senja", Name: "Blok M"}
)

func activeVoucher(expiresAt time.Time) entity.Voucher {
	return entity.Voucher{
		ID: "V-5001", CampaignID: "C-1001", CampaignTitle: "Lunch Rush", MerchantName: "Pizza Palazzo",
		CustomerID: "U-2001", State: enum.VoucherStateActive,
		ClaimedAt: expiresAt.Add(-6 * time.Hour), ExpiresAt: expiresAt,
	}
}

func pizzaCampaign() entity.Campaign {
	return entity.Campaign{
		ID: "C-1001", MerchantID: "M-01", MerchantName: "Pizza Palazzo", Title: "Lunch Rush",
		MinTransactionIDR: 100000, ExpiresAt: time.Date(2026, 11, 25, 16, 59, 0, 0, time.UTC),
	}
}

func TestEvaluateValidation(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 40, 50, 0, time.UTC)
	campaign := pizzaCampaign()

	tests := []struct {
		name             string
		voucher          entity.Voucher
		outlet           entity.Outlet
		participating    bool
		now              time.Time
		expectedReason   enum.ValidationReason
		expectedEligible bool
	}{
		{
			name:             "valid - active voucher at participating outlet",
			voucher:          activeVoucher(campaign.ExpiresAt),
			outlet:           pizzaOutlet,
			participating:    true,
			now:              now,
			expectedReason:   enum.ValidationReasonValid,
			expectedEligible: true,
		},
		{
			name:             "not honoured - foreign merchant outlet (MV05)",
			voucher:          activeVoucher(campaign.ExpiresAt),
			outlet:           kopiOutlet,
			participating:    true,
			now:              now,
			expectedReason:   enum.ValidationReasonNotHonoured,
			expectedEligible: false,
		},
		{
			name:             "not honoured - merchant matches but outlet not participating",
			voucher:          activeVoucher(campaign.ExpiresAt),
			outlet:           pizzaOutlet,
			participating:    false,
			now:              now,
			expectedReason:   enum.ValidationReasonNotHonoured,
			expectedEligible: false,
		},
		{
			name: "already redeemed before other checks",
			voucher: func() entity.Voucher {
				v := activeVoucher(campaign.ExpiresAt)
				v.State = enum.VoucherStateRedeemed
				return v
			}(),
			outlet:           pizzaOutlet,
			participating:    true,
			now:              now,
			expectedReason:   enum.ValidationReasonAlreadyRedeemed,
			expectedEligible: false,
		},
		{
			name:             "expired exactly at exclusive expiry boundary",
			voucher:          activeVoucher(campaign.ExpiresAt),
			outlet:           pizzaOutlet,
			participating:    true,
			now:              campaign.ExpiresAt,
			expectedReason:   enum.ValidationReasonExpired,
			expectedEligible: false,
		},
		{
			name:             "expired after expiry",
			voucher:          activeVoucher(campaign.ExpiresAt),
			outlet:           pizzaOutlet,
			participating:    true,
			now:              campaign.ExpiresAt.Add(time.Minute),
			expectedReason:   enum.ValidationReasonExpired,
			expectedEligible: false,
		},
		{
			name: "not honoured outranks redeemed state (anti-leak)",
			voucher: func() entity.Voucher {
				v := activeVoucher(campaign.ExpiresAt)
				v.State = enum.VoucherStateRedeemed
				return v
			}(),
			outlet:           kopiOutlet,
			participating:    false,
			now:              now,
			expectedReason:   enum.ValidationReasonNotHonoured,
			expectedEligible: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := service.EvaluateValidation(tt.voucher, campaign, tt.outlet, tt.participating, tt.now)

			assert.Equal(t, tt.expectedReason, reason)
			assert.Equal(t, tt.expectedEligible, reason.Eligible())
		})
	}
}

func TestEvaluateValidationClaimWindowClosedVoucherStillValid(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 41, 0, 0, time.UTC)
	campaign := pizzaCampaign()

	// Campaign claim window (EndsAt) closed hours ago while the voucher stays valid (MR08):
	// eligibility is judged from the voucher expiry only; claim window is not consulted.
	voucher := activeVoucher(campaign.ExpiresAt)

	reason := service.EvaluateValidation(voucher, campaign, pizzaOutlet, true, now)

	assert.Equal(t, enum.ValidationReasonValid, reason)
}

func TestEvaluateRedemptionEligibility(t *testing.T) {
	campaign := pizzaCampaign()
	voucher := activeVoucher(campaign.ExpiresAt)

	tests := []struct {
		name          string
		voucher       entity.Voucher
		outlet        entity.Outlet
		participating bool
		billAmountIDR int64
		now           time.Time
		expectedErr   error
	}{
		{
			name:          "eligible - bill above minimum",
			voucher:       voucher,
			outlet:        pizzaOutlet,
			participating: true,
			billAmountIDR: 128000,
			now:           campaign.ExpiresAt.Add(-time.Hour),
			expectedErr:   nil,
		},
		{
			name:          "eligible - bill exactly at inclusive minimum",
			voucher:       voucher,
			outlet:        pizzaOutlet,
			participating: true,
			billAmountIDR: 100000,
			now:           campaign.ExpiresAt.Add(-time.Hour),
			expectedErr:   nil,
		},
		{
			name:          "below minimum - one rupiah short (422)",
			voucher:       voucher,
			outlet:        pizzaOutlet,
			participating: true,
			billAmountIDR: 99999,
			now:           campaign.ExpiresAt.Add(-time.Hour),
			expectedErr:   domainerr.ErrBelowMinimum,
		},
		{
			name:          "already redeemed (409)",
			voucher:       func() entity.Voucher { v := voucher; v.State = enum.VoucherStateRedeemed; return v }(),
			outlet:        pizzaOutlet,
			participating: true,
			billAmountIDR: 128000,
			now:           campaign.ExpiresAt.Add(-time.Hour),
			expectedErr:   domainerr.ErrAlreadyRedeemed,
		},
		{
			name:          "expired at exclusive boundary (409)",
			voucher:       voucher,
			outlet:        pizzaOutlet,
			participating: true,
			billAmountIDR: 128000,
			now:           campaign.ExpiresAt,
			expectedErr:   domainerr.ErrVoucherExpired,
		},
		{
			name:          "foreign outlet rejected as forbidden scope (403)",
			voucher:       voucher,
			outlet:        kopiOutlet,
			participating: true,
			billAmountIDR: 128000,
			now:           campaign.ExpiresAt.Add(-time.Hour),
			expectedErr:   domainerr.ErrForbidden,
		},
		{
			name:          "non participating outlet rejected as forbidden scope (403)",
			voucher:       voucher,
			outlet:        pizzaOutlet,
			participating: false,
			billAmountIDR: 128000,
			now:           campaign.ExpiresAt.Add(-time.Hour),
			expectedErr:   domainerr.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.EvaluateRedemptionEligibility(tt.voucher, campaign, tt.outlet, tt.participating, tt.billAmountIDR, tt.now)

			if tt.expectedErr == nil {
				require.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tt.expectedErr)
		})
	}
}

func TestEvaluateRedemptionEligibilityClaimWindowClosedStillRedeemable(t *testing.T) {
	campaign := pizzaCampaign()
	voucher := activeVoucher(campaign.ExpiresAt)
	now := campaign.ExpiresAt.Add(-time.Hour)

	// Claim window closure never expires an issued voucher (MR08).
	err := service.EvaluateRedemptionEligibility(voucher, campaign, pizzaOutlet, true, 128000, now)

	require.NoError(t, err)
}
