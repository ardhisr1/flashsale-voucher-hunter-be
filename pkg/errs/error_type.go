package errs

import "net/http"

// Type represents the category of an error.
type Type uint

const (
	// Business represents expected business logic errors (validation, not found, conflict, etc.)
	Business Type = iota
	// Technical represents unexpected infrastructure/system errors (database, network, etc.)
	Technical
	// NotFound represents that the requested data cannot be found
	NotFound
	// Unauthenticated represents missing, invalid, or expired session credentials
	Unauthenticated
	// Forbidden represents unauthorized role, scope, or origin access
	Forbidden
	// Conflict represents resource state or idempotency conflicts
	Conflict
	// Unprocessable represents semantic business rule rejections
	Unprocessable
	// RateLimited represents rate limit throttling
	RateLimited
	// Unavailable represents temporary service unavailability
	Unavailable
)

// String returns the string representation of the error type.
func (t Type) String() string {
	switch t {
	case Business:
		return "BUSINESS"
	case Technical:
		return "TECHNICAL"
	case NotFound:
		return "NOT_FOUND"
	case Unauthenticated:
		return "UNAUTHENTICATED"
	case Forbidden:
		return "FORBIDDEN"
	case Conflict:
		return "CONFLICT"
	case Unprocessable:
		return "UNPROCESSABLE"
	case RateLimited:
		return "RATE_LIMITED"
	case Unavailable:
		return "UNAVAILABLE"
	default:
		return "UNKNOWN"
	}
}

// HTTPStatusCode returns the default HTTP status code for this error type.
func (t Type) HTTPStatusCode() int {
	switch t {
	case Business:
		return http.StatusBadRequest
	case Technical:
		return http.StatusInternalServerError
	case NotFound:
		return http.StatusNotFound
	case Unauthenticated:
		return http.StatusUnauthorized
	case Forbidden:
		return http.StatusForbidden
	case Conflict:
		return http.StatusConflict
	case Unprocessable:
		return http.StatusUnprocessableEntity
	case RateLimited:
		return http.StatusTooManyRequests
	case Unavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
