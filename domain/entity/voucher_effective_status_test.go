package entity_test

import (
	"testing"
	"time"

	"goproject/domain/enum"
	"goproject/test/testdata"

	"github.com/stretchr/testify/assert"
)

func TestVoucherEffectiveStatus(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	expiresAt := now.Add(11 * time.Hour)
	claimedAt := now.Add(-2 * time.Hour)
	redeemedAt := claimedAt.Add(time.Hour)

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
			voucher := testdata.Voucher("V-5001", "C-1001", "Lunch Rush", "Pizza Palazzo", "U-2001", "0ea2ef57580c00ea235ed45141e03e9ca38a41448401246bdef6467e8f766c8c", claimedAt, expiresAt)
			voucher.State = tt.state
			voucher.RedeemedAt = tt.redeemedAt

			assert.Equal(t, tt.expectedState, voucher.EffectiveStatus(tt.now))
		})
	}
}
