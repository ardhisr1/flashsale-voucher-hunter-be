package entity

import (
	"time"

	"goproject/domain/enum"
)

// Activity records a merchant-side validation or redemption attempt and its outcome.
// Detail must never contain voucher tokens, secrets, or session material (MR19).
type Activity struct {
	ID        string
	UserID    string
	OutletID  *string
	VoucherID *string
	Operation enum.ActivityOperation
	Outcome   string
	RequestID string
	Detail    map[string]any
	CreatedAt time.Time
}
