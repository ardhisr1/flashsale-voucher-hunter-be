package entity

import "time"

// Redemption is the single successful usage record of a voucher.
// The UNIQUE(voucher_id) constraint guarantees at most one success per voucher (MR10).
type Redemption struct {
	ID            string
	VoucherID     string
	StaffID       string
	OutletID      string
	BillAmountIDr int64
	RedeemedAt    time.Time
}
