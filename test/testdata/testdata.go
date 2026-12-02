package testdata

import (
	"time"

	"goproject/domain/entity"
	"goproject/domain/enum"
)

// Voucher builds a valid voucher fixture via the domain constructor.
// Panics on invalid input so tests fail loudly on bad fixtures.
func Voucher(id, campaignID, campaignTitle, merchantName, customerID, codeHash string, claimedAt, expiresAt time.Time) entity.Voucher {
	voucher, err := entity.NewClaimedVoucher(id, campaignID, campaignTitle, merchantName, customerID, codeHash, nil, claimedAt, expiresAt)
	if err != nil {
		panic(err)
	}
	return voucher
}

// Actor builds an authenticated actor fixture.
func Actor(userID string, role enum.Role) entity.Actor {
	return entity.Actor{
		UserID: userID,
		Role:   role,
	}
}
