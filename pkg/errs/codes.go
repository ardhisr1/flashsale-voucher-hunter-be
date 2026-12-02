package errs

// CodeUndefined Default fallback code for undefined errors
const (
	CodeUndefined = "UNDEFINED"
)

// ErrInvalidEmail Business error codes
var (
	ErrInvalidEmail       = CodeError{"INVALID_EMAIL", Business}
	ErrYourEntityNotFound = CodeError{"YOUR_ENTITY_NOT_FOUND", NotFound}
)

// BE-2 contract business codes (wallet listing, merchant validation, merchant redemption)
var (
	ErrUnauthenticated     = CodeError{"UNAUTHENTICATED", Unauthorized}
	ErrForbidden           = CodeError{"FORBIDDEN", Forbidden}
	ErrRequestInvalid      = CodeError{"REQUEST_INVALID", Business}
	ErrResourceNotFound    = CodeError{"RESOURCE_NOT_FOUND", NotFound}
	ErrAlreadyRedeemed     = CodeError{"ALREADY_REDEEMED", Conflict}
	ErrVoucherExpired      = CodeError{"VOUCHER_EXPIRED", Conflict}
	ErrIdempotencyConflict = CodeError{"IDEMPOTENCY_CONFLICT", Conflict}
	ErrRequestInProgress   = CodeError{"REQUEST_IN_PROGRESS", Conflict}
	ErrBelowMinimum        = CodeError{"BELOW_MINIMUM", Unprocessable}
	ErrRateLimited         = CodeError{"RATE_LIMITED", RateLimited}
	ErrUnavailable         = CodeError{"TEMPORARILY_UNAVAILABLE", Unavailable}
)

// ErrFetchYourEntity Repository error codes
var (
	ErrFetchYourEntity  = CodeError{"FAILED_FETCH_YOUR_ENTITY", Technical}
	ErrInsertYourEntity = CodeError{"FAILED_INSERT_YOUR_ENTITY", Technical}
)
