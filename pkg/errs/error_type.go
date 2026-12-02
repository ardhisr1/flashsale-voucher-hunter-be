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
	default:
		return http.StatusInternalServerError
	}
}

