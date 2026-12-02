package testdata

import (
	"time"

	"goproject/domain/entity"
	"goproject/domain/enum"
)

// Voucher builds a voucher fixture for tests.
func Voucher(id, campaignID, customerID string, state enum.VoucherState, claimedAt, expiresAt time.Time, redeemedAt *time.Time) entity.Voucher {
	return entity.Voucher{
		ID:         id,
		CampaignID: campaignID,
		CustomerID: customerID,
		State:      state,
		ClaimedAt:  claimedAt,
		ExpiresAt:  expiresAt,
		RedeemedAt: redeemedAt,
	}
}

// User builds a user fixture for tests.
func User(id, name, email string, role enum.UserRole) entity.User {
	return entity.User{
		ID:    id,
		Name:  name,
		Email: email,
		Role:  role,
	}
}
