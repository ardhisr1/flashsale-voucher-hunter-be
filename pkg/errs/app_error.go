package errs

import (
	"errors"
	"fmt"
	"maps"
)

// Error represents a structured application error with type classification, error code, and template data.
// It supports multi-language error messages through i18n integration and can be used across all layers.
type Error struct {
	Type         Type
	Code         string
	Err          error
	TemplateData map[string]any // Data for message template interpolation
}

// Error returns the formatted error message including type, code, and underlying error.
func (e *Error) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("[%s] %s", e.Type, e.Code)
	}
	return fmt.Sprintf("[%s] %s: %v", e.Type, e.Code, e.Err)
}

// Unwrap returns the underlying error for error chain traversal.
func (e *Error) Unwrap() error {
	return e.Err
}

// Is reports whether the target error matches this Error.
// It matches if the target is an Error with the same Type and Code.
func (e *Error) Is(target error) bool {
	err, isFound := errors.AsType[*Error](target)
	if isFound {
		return e.Type == err.Type && e.Code == err.Code
	}
	return false
}

// WithData adds template data for message interpolation.
// Returns a new Error with the added data (immutable).
func (e *Error) WithData(key string, value any) *Error {
	newData := make(map[string]any)
	maps.Copy(newData, e.TemplateData)
	newData[key] = value
	return &Error{
		Type:         e.Type,
		Code:         e.Code,
		Err:          e.Err,
		TemplateData: newData,
	}
}

// WithDataMap adds multiple template data entries for message interpolation.
// Returns a new Error with the added data (immutable).
func (e *Error) WithDataMap(data map[string]any) *Error {
	newData := make(map[string]any)
	maps.Copy(newData, e.TemplateData)
	maps.Copy(newData, data)
	return &Error{
		Type:         e.Type,
		Code:         e.Code,
		Err:          e.Err,
		TemplateData: newData,
	}
}

// --- Constructors ---

// New creates a new Error with the specified type, code, and underlying error.
func New(errType Type, code string, err error) *Error {
	return &Error{
		Type: errType,
		Code: code,
		Err:  err,
	}
}

// NewBusiness creates a new business logic error.
// Business errors represent expected failures like validation errors, not found, etc.
func NewBusiness(code string, err error) *Error {
	return New(Business, code, err)
}

// NewTechnical creates a new technical/infrastructure error.
// Technical errors represent unexpected failures like database errors, network issues, etc.
func NewTechnical(code string, err error) *Error {
	return New(Technical, code, err)
}

// --- Layer-Specific Constructors ---
// These make it clear which layer the error originates from while maintaining the same error type.

// NewDomain creates a business error from the domain layer.
// Use for domain rule violations, invariant failures, etc.
func NewDomain(code string, err error) *Error {
	return NewBusiness(code, err)
}

// NewApplication creates a business error from the application layer.
// Use for use case failures, workflow errors, etc.
func NewApplication(code string, err error) *Error {
	return NewBusiness(code, err)
}

// NewInfrastructure creates a technical error from the infrastructure layer.
// Use for database failures, external service errors, etc.
func NewInfrastructure(code string, err error) *Error {
	return NewTechnical(code, err)
}

// NewValidation creates a business error for validation failures.
// Use for input validation errors at any layer.
func NewValidation(code string, err error) *Error {
	return NewBusiness(code, err)
}

// NewNotFound creates a business error for resource not found.
func NewNotFound(code string, err error) *Error {
	return NewBusiness(code, err)
}

// NewUnauthorized creates a business error for unauthorized access.
func NewUnauthorized(code string, err error) *Error {
	return NewBusiness(code, err)
}

// NewConflict creates a business error for resource conflicts.
func NewConflict(code string, err error) *Error {
	return NewBusiness(code, err)
}

// --- Helper Functions ---

// As extracts an Error from the error chain.
// Returns nil if no Error is found in the chain.
func As(err error) *Error {
	e, isFound := errors.AsType[*Error](err)
	if isFound {
		return e
	}
	ce, isFound := errors.AsType[CodeError](err)
	if isFound {
		return &Error{
			Type: ce.Type,
			Code: ce.Value,
			Err:  nil,
		}
	}
	return nil
}

// GetCode extracts the error code from an error.
// Returns empty string if the error is not an Error.
func GetCode(err error) string {
	if e := As(err); e != nil {
		return e.Code
	}
	return ""
}

// GetType extracts the error type from an error.
// Returns Technical as default if the error is not an Error.
func GetType(err error) Type {
	if e := As(err); e != nil {
		return e.Type
	}
	return Technical
}

// GetTemplateData extracts template data from an error.
// Returns nil if the error is not an Error or has no template data.
func GetTemplateData(err error) map[string]any {
	if e := As(err); e != nil {
		return e.TemplateData
	}
	return nil
}

// IsBusiness checks if the error is a business error.
func IsBusiness(err error) bool {
	return GetType(err) == Business
}

// IsTechnical checks if the error is a technical error.
func IsTechnical(err error) bool {
	return GetType(err) == Technical
}

// HasCode checks if the error has a specific error code.
func HasCode(err error, code string) bool {
	return GetCode(err) == code
}

// Wrap wraps an error with an Error, preserving the original error in the chain.
func Wrap(err error, errType Type, code string) *Error {
	return New(errType, code, err)
}
