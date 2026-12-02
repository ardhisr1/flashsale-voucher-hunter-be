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
	// Unauthorized represents missing, invalid, or expired authentication (HTTP 401)
	Unauthorized
	// Forbidden represents insufficient access scope or role (HTTP 403)
	Forbidden
	// Conflict represents a state conflict with the current resource state (HTTP 409)
	Conflict
	// Unprocessable represents a semantically invalid request against business rules (HTTP 422)
	Unprocessable
	// RateLimited represents too many requests (HTTP 429)
	RateLimited
	// Unavailable represents a temporarily unavailable service (HTTP 503)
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
	case Unauthorized:
		return "UNAUTHORIZED"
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
	case Unauthorized:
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
