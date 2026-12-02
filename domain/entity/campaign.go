package entity

import "time"

// Campaign is the promotion a voucher belongs to.
// Only fields required by BE-2 flows are modeled; BE-1 may extend the definition.
type Campaign struct {
	ID                string
	MerchantID        string
	Title             string
	MinTransactionIDr int64
	ExpiresAt         time.Time
}
