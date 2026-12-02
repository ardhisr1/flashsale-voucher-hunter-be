package validation

import (
	"errors"

	"goproject/pkg/errs"
	"goproject/pkg/httpresponse"
)

// Validation error codes (VAL prefix for validation).
// These codes are used in TOML localization files.
var (
	// ErrValidationFailed is the generic validation error code.
	ErrValidationFailed = errs.CodeError{Value: "VALIDATION_FAILED", Type: errs.Business}

	// Field-level validation error codes
	ErrRequired = errs.CodeError{Value: "FIELD_IS_REQUIRED", Type: errs.Business}
	ErrEmail    = errs.CodeError{Value: "FIELD_MUST_VALID_EMAIL", Type: errs.Business}
	ErrMin      = errs.CodeError{Value: "FIELD_MUST_LEAST_CHARACTERS", Type: errs.Business}
	ErrMax      = errs.CodeError{Value: "FIELD_MUST_MOST_CHARACTERS", Type: errs.Business}
	ErrLen      = errs.CodeError{Value: "FIELD_EXACTLY_CHARACTERS", Type: errs.Business}
	ErrNumeric  = errs.CodeError{Value: "FIELD_MUST_NUMBER", Type: errs.Business}
	ErrAlpha    = errs.CodeError{Value: "FIELD_MUST_LETTERS", Type: errs.Business}
	ErrAlphaNum = errs.CodeError{Value: "FIELD_MUST_LETTERS_AND_NUMBERS", Type: errs.Business}
	ErrURL      = errs.CodeError{Value: "FIELD_MUST_URL", Type: errs.Business}
	ErrUUID     = errs.CodeError{Value: "FIELD_MUST_UUID", Type: errs.Business}
	ErrGT       = errs.CodeError{Value: "FIELD_MUST_GREATER", Type: errs.Business}
	ErrGTE      = errs.CodeError{Value: "FIELD_MUST_GREATER_OR_EQUAL", Type: errs.Business}
	ErrLT       = errs.CodeError{Value: "FIELD_MUST_LESS", Type: errs.Business}
	ErrLTE      = errs.CodeError{Value: "FIELD_MUST_LESS_OR_EQUAL", Type: errs.Business}
	ErrOneOf    = errs.CodeError{Value: "FIELD_MUST_BE", Type: errs.Business}
	ErrUnknown  = errs.CodeError{Value: "FIELD_IS_INVALID", Type: errs.Business}
)

// tagToCode maps validator tags to error codes.
var tagToCode = map[string]errs.CodeError{
	"required":        ErrRequired,
	"email":           ErrEmail,
	"min":             ErrMin,
	"max":             ErrMax,
	"len":             ErrLen,
	"numeric":         ErrNumeric,
	"alpha":           ErrAlpha,
	"alphanum":        ErrAlphaNum,
	"url":             ErrURL,
	"uuid":            ErrUUID,
	"uuid4":           ErrUUID,
	"gt":              ErrGT,
	"gte":             ErrGTE,
	"lt":              ErrLT,
	"lte":             ErrLTE,
	"oneof":           ErrOneOf,
	"required_if":     ErrRequired,
	"required_with":   ErrRequired,
	"required_unless": ErrRequired,
}

// TagToErrorCode converts a validator tag to an error code string.
func TagToErrorCode(tag string) string {
	if code, ok := tagToCode[tag]; ok {
		return code.Value
	}
	return ErrUnknown.Value
}

// FieldError represents a single field validation error.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Tag     string `json:"-"`
	Value   any    `json:"-"`
}

// ValidationError represents a collection of validation errors.
// It implements the error interface and integrates with the errs package.
type ValidationError struct {
	Errors []FieldError
}

// Error implements the error interface.
func (v *ValidationError) Error() string {
	if len(v.Errors) == 0 {
		return "validation failed"
	}
	return "validation failed: " + v.Errors[0].Message
}

// GetFieldErrors returns field errors in the format expected by httpresponse.
// This method is used by httpresponse.NewError to detect validation errors.
func (v *ValidationError) GetFieldErrors() []httpresponse.FieldErrorInfo {
	fieldErrors := make([]httpresponse.FieldErrorInfo, 0, len(v.Errors))
	for _, fe := range v.Errors {
		fieldErrors = append(fieldErrors, httpresponse.FieldErrorInfo{
			Field:   fe.Field,
			Code:    fe.Code,
			Message: fe.Message,
		})
	}
	return fieldErrors
}

// FirstError returns the first validation error, or nil if none.
func (v *ValidationError) FirstError() *FieldError {
	if len(v.Errors) > 0 {
		return &v.Errors[0]
	}
	return nil
}

// HasErrors returns true if there are validation errors.
func (v *ValidationError) HasErrors() bool {
	return len(v.Errors) > 0
}

// IsValidationError checks if an error is a ValidationError.
func IsValidationError(err error) bool {
	var v *ValidationError
	return errors.As(err, &v)
}

// AsValidationError extracts a ValidationError from an error.
// Returns nil if the error is not a ValidationError.
func AsValidationError(err error) *ValidationError {
	var v *ValidationError
	if errors.As(err, &v) {
		return v
	}
	return nil
}
