package httpresponse

import (
	"context"
	"net/http"

	"goproject/pkg/errs"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Status represents the response status.
type Status string

const (
	StatusSuccess Status = "success"
	StatusFail    Status = "fail"
	StatusError   Status = "error"
)

// StatusFromError determines the appropriate status based on the error type.
func StatusFromError(err error) Status {
	if err == nil {
		return StatusSuccess
	}
	if errs.IsTechnical(err) {
		return StatusError
	}
	return StatusFail
}

// SubError represents a sub-error in the error collection (e.g., validation field errors).
type SubError struct {
	Field   string `json:"field,omitempty"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ErrorDetail represents the error detail in a response.
type ErrorDetail struct {
	Code    string     `json:"code"`
	Message string     `json:"message"`
	Errors  []SubError `json:"errors,omitempty"`
}

// Localizer holds language-specific localizers.
type Localizer struct {
	EN *i18n.Localizer
	ID *i18n.Localizer
}

type languageKey struct{}
type localizerKey struct{}

// LanguageContextKey returns the context key for language.
func LanguageContextKey() any {
	return languageKey{}
}

// LocalizerContextKey returns the context key for localizer.
func LocalizerContextKey() any {
	return localizerKey{}
}

// WithLocalizer adds the localizer to context.
func WithLocalizer(ctx context.Context, l Localizer) context.Context {
	return context.WithValue(ctx, localizerKey{}, l)
}

// getLocalizer retrieves the localizer from context and selects the appropriate language.
func getLocalizer(ctx context.Context) *i18n.Localizer {
	l, ok := ctx.Value(localizerKey{}).(Localizer)
	if !ok {
		return nil
	}
	lang, _ := ctx.Value(languageKey{}).(string)
	if lang == "id" {
		return l.ID
	}
	return l.EN
}

// ErrorResponse is the standard error response format.
type ErrorResponse struct {
	Status Status       `json:"status"`
	Error  *ErrorDetail `json:"error,omitempty"`
}

// FieldErrorInfo represents a single field validation error info.
type FieldErrorInfo struct {
	Field   string
	Code    string
	Message string
}

// NewError creates a ResponseError with consistent error format.
// Localizer is retrieved from context (set via middleware).
// Handles both regular errors and validation errors with sub-errors.
func NewError(ctx context.Context, err error) *httpmanager.ResponseError[ErrorResponse] {
	// Check if it's a validation error with sub-errors
	if ve, ok := err.(interface{ GetFieldErrors() []FieldErrorInfo }); ok {
		fieldErrors := ve.GetFieldErrors()
		if len(fieldErrors) > 0 {
			subErrors := make([]SubError, 0, len(fieldErrors))
			for _, fe := range fieldErrors {
				subErrors = append(subErrors, SubError(fe))
			}

			mainCode := "VAL0001"
			mainMessage := "Validation failed"
			localizer := getLocalizer(ctx)
			if localizer != nil {
				if msg, locErr := localizer.Localize(&i18n.LocalizeConfig{MessageID: mainCode}); locErr == nil && msg != "" {
					mainMessage = msg
				}
			}

			return &httpmanager.ResponseError[ErrorResponse]{
				Err:        err,
				StatusCode: http.StatusBadRequest,
				Body: ErrorResponse{
					Status: StatusFail,
					Error: &ErrorDetail{
						Code:    mainCode,
						Message: mainMessage,
						Errors:  subErrors,
					},
				},
			}
		}
	}

	var errorDetail *ErrorDetail
	if e := errs.As(err); e != nil {
		errorDetail = &ErrorDetail{
			Code:    e.Code,
			Message: errs.MessageFromError(getLocalizer(ctx), err),
		}
	}

	return &httpmanager.ResponseError[ErrorResponse]{
		Err:        err,
		StatusCode: errs.HTTPStatusCode(err),
		Body: ErrorResponse{
			Status: StatusFromError(err),
			Error:  errorDetail,
		},
	}
}
