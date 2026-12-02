package entity_test

import (
	"testing"
	"time"

	"goproject/domain/enum"
	"goproject/test/testdata"

	"github.com/stretchr/testify/assert"
)

var jakarta = time.FixedZone("WIB", 7*60*60)

func TestVoucherEffectiveStatus(t *testing.T) {
	expiresAt := time.Date(2026, 11, 25, 16, 59, 0, 0, jakarta)
	claimedAt := expiresAt.Add(-6 * time.Hour)
	redeemedAt := claimedAt.Add(10 * time.Minute)

	tests := []struct {
		name          string
		state         enum.VoucherState
		redeemedAt    *time.Time
		now           time.Time
		expectedState enum.VoucherStatus
	}{
		{
			name:          "active before expiry",
			state:         enum.VoucherStateActive,
			now:           expiresAt.Add(-time.Minute),
			expectedState: enum.VoucherStatusActive,
		},
		{
			name:          "expired exactly at exclusive expiry boundary",
			state:         enum.VoucherStateActive,
			now:           expiresAt,
			expectedState: enum.VoucherStatusExpired,
		},
		{
			name:          "expired after expiry",
			state:         enum.VoucherStateActive,
			now:           expiresAt.Add(time.Minute),
			expectedState: enum.VoucherStatusExpired,
		},
		{
			name:          "redeemed stays redeemed before expiry",
			state:         enum.VoucherStateRedeemed,
			redeemedAt:    &redeemedAt,
			now:           expiresAt.Add(-time.Minute),
			expectedState: enum.VoucherStatusRedeemed,
		},
		{
			name:          "redeemed stays redeemed after expiry (VL04)",
			state:         enum.VoucherStateRedeemed,
			redeemedAt:    &redeemedAt,
			now:           expiresAt.Add(time.Hour),
			expectedState: enum.VoucherStatusRedeemed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			voucher := testdata.Voucher("V-5001", "C-1001", "U-2001", tt.state, claimedAt, expiresAt, tt.redeemedAt)

			assert.Equal(t, tt.expectedState, voucher.EffectiveStatus(tt.now))
		})
	}
}

func TestVoucherView(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 2, 12, 0, jakarta)
	expiresAt := now.Add(11 * time.Hour)
	claimedAt := now.Add(-2 * time.Minute)

	voucher := testdata.Voucher("V-5001", "C-1001", "U-2001", enum.VoucherStateActive, claimedAt, expiresAt, nil)

	view := voucher.View("Lunch Rush – Pizza 50%", "Pizza Palazzo", now)

	assert.Equal(t, "V-5001", view.ID)
	assert.Equal(t, "C-1001", view.CampaignID)
	assert.Equal(t, "Lunch Rush – Pizza 50%", view.CampaignTitle)
	assert.Equal(t, "Pizza Palazzo", view.MerchantName)
	assert.Equal(t, enum.VoucherStatusActive, view.Status)
	assert.Equal(t, claimedAt, view.ClaimedAt)
	assert.Equal(t, expiresAt, view.ExpiresAt)
	assert.Nil(t, view.RedeemedAt)
}
