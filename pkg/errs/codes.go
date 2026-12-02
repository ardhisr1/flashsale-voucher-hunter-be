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

