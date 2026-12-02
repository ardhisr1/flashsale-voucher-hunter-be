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

// ErrFetchYourEntity Repository error codes
var (
	ErrFetchYourEntity  = CodeError{"FAILED_FETCH_YOUR_ENTITY", Technical}
	ErrInsertYourEntity = CodeError{"FAILED_INSERT_YOUR_ENTITY", Technical}
)

// Flash Voucher Hunter API contract error codes
var (
	ErrRequestInvalid         = CodeError{"REQUEST_INVALID", Business}
	ErrUnauthenticated        = CodeError{"UNAUTHENTICATED", Unauthenticated}
	ErrForbidden              = CodeError{"FORBIDDEN", Forbidden}
	ErrResourceNotFound       = CodeError{"RESOURCE_NOT_FOUND", NotFound}
	ErrCampaignNotLive        = CodeError{"CAMPAIGN_NOT_LIVE", Conflict}
	ErrSoldOut                = CodeError{"SOLD_OUT", Conflict}
	ErrClaimLimitReached      = CodeError{"CLAIM_LIMIT_REACHED", Conflict}
	ErrIdempotencyConflict    = CodeError{"IDEMPOTENCY_CONFLICT", Conflict}
	ErrRequestInProgress      = CodeError{"REQUEST_IN_PROGRESS", Conflict}
	ErrRateLimited            = CodeError{"RATE_LIMITED", RateLimited}
	ErrServerError            = CodeError{"SERVER_ERROR", Technical}
	ErrTemporarilyUnavailable = CodeError{"TEMPORARILY_UNAVAILABLE", Unavailable}
)

// BE-2 merchant redemption contract error codes
var (
	ErrAlreadyRedeemed = CodeError{"ALREADY_REDEEMED", Conflict}
	ErrVoucherExpired  = CodeError{"VOUCHER_EXPIRED", Conflict}
	ErrBelowMinimum    = CodeError{"BELOW_MINIMUM", Unprocessable}
)
