package domainerr

import "errors"

// Pure domain and application sentinel errors (independent of HTTP/i18n infrastructure).
var (
	ErrRequestInvalid      = errors.New("request invalid")
	ErrUnauthenticated     = errors.New("unauthenticated")
	ErrForbidden           = errors.New("forbidden")
	ErrResourceNotFound    = errors.New("resource not found")
	ErrCampaignNotLive     = errors.New("campaign not live")
	ErrSoldOut             = errors.New("campaign sold out")
	ErrClaimLimitReached   = errors.New("claim limit reached")
	ErrIdempotencyConflict = errors.New("idempotency conflict")
	ErrRequestInProgress   = errors.New("request in progress")
	ErrAlreadyRedeemed     = errors.New("voucher already redeemed")
	ErrVoucherExpired      = errors.New("voucher expired")
	ErrBelowMinimum        = errors.New("bill amount below campaign minimum")
	ErrInternal            = errors.New("internal domain error")
)
