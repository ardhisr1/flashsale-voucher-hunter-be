package repository

import (
	"context"
	"time"

	"goproject/domain/entity"
	"goproject/domain/enum"
)

// WalletFilter holds validated filter and pagination criteria for the customer wallet.
// Status filters by effective state before pagination; the cursor pair follows the
// claimed_at DESC, id DESC keyset ordering.
type WalletFilter struct {
	CustomerID      string
	Status          *enum.VoucherStatus
	CursorTimestamp *time.Time
	CursorID        string
	Limit           int
}

// WalletListResult represents one page of customer vouchers at a server snapshot.
// NextCursor is nil when no further page exists (VL08).
type WalletListResult struct {
	Items      []entity.Voucher
	NextCursor *string
	ServerTime time.Time
}

// WalletRepository defines read operations for the customer voucher wallet.
// Results never expose code hashes or protected codes (VL09).
type WalletRepository interface {
	ListByCustomer(ctx context.Context, filter WalletFilter) (WalletListResult, error)
}
