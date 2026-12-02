package repository

import (
	"context"

	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/pkg/errs"
	"goproject/pkg/pagination"
)

var ErrFetchWallet = errs.CodeError{Value: "FAILED_FETCH_WALLET", Type: errs.Technical}

// WalletListParams carries the customer wallet query boundary.
// Status filters by effective state before pagination; cursor is the opaque keyset token.
type WalletListParams struct {
	CustomerID string
	Status     *enum.VoucherStatus
	Cursor     *pagination.Cursor
	Limit      int
}

// WalletPage is one page of the customer wallet listing.
// NextCursor is nil when no further page exists (VL08).
type WalletPage struct {
	Items      []entity.VoucherView
	NextCursor *string
}

// WalletReadRepository defines read access to the customer voucher wallet.
type WalletReadRepository interface {
	// ListByCustomer returns one page of vouchers owned by the given customer,
	// projected with campaign title and merchant name in a single JOIN query.
	ListByCustomer(ctx context.Context, params WalletListParams) (WalletPage, error)
}
