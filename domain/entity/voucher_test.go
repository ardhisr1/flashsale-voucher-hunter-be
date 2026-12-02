package entity_test

import (
	"testing"
	"time"

	"goproject/domain/entity"
	"goproject/domain/enum"
)

func TestNewClaimedVoucher(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 7, 0, time.FixedZone("WIB", 7*3600))
	exp := time.Date(2026, 11, 25, 23, 59, 0, 0, time.FixedZone("WIB", 7*3600))

	tests := []struct {
		name       string
		id         string
		campaignID string
		customerID string
		codeHash   string
		claimedAt  time.Time
		expiresAt  time.Time
		wantErr    bool
	}{
		{
			name:       "success - valid active voucher",
			id:         "V-5001",
			campaignID: "C-1001",
			customerID: "U-2001",
			codeHash:   "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			claimedAt:  now,
			expiresAt:  exp,
			wantErr:    false,
		},
		{
			name:       "error - missing customer ID",
			id:         "V-5001",
			campaignID: "C-1001",
			customerID: "",
			codeHash:   "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			claimedAt:  now,
			expiresAt:  exp,
			wantErr:    true,
		},
		{
			name:       "error - expiresAt not after claimedAt",
			id:         "V-5001",
			campaignID: "C-1001",
			customerID: "U-2001",
			codeHash:   "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			claimedAt:  now,
			expiresAt:  now,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, err := entity.NewClaimedVoucher(
				tt.id,
				tt.campaignID,
				"Lunch Rush - Pizza 50%",
				"Pizza Palazzo",
				tt.customerID,
				tt.codeHash,
				[]byte("encrypted"),
				tt.claimedAt,
				tt.expiresAt,
			)
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr=%v, got err=%v", tt.wantErr, err)
			}
			if tt.wantErr {
				return
			}
			if v.State != enum.VoucherStateActive || v.RedeemedAt != nil {
				t.Fatalf("expected ACTIVE voucher with nil RedeemedAt, got %+v", v)
			}
		})
	}
}
