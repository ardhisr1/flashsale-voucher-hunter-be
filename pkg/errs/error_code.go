package errs

import (
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// CodeError represents a typed error code with its associated error type.
// Implements the error interface so it can be returned directly.
type CodeError struct {
	Value string
	Type  Type
}

// Error implements the error interface.
func (c CodeError) Error() string {
	return c.Value
}

// Wrap creates an Error by wrapping the given error with this code.
func (c CodeError) Wrap(err error) *Error {
	return New(c.Type, c.Value, err)
}

// WithData creates an Error with template data for message interpolation.
func (c CodeError) WithData(key string, value any) *Error {
	return New(c.Type, c.Value, nil).WithData(key, value)
}

// Message returns the localized message for the given error code.
// Returns empty string if localization fails.
func Message(localizer *i18n.Localizer, code string) string {
	if localizer == nil || code == "" {
		return ""
	}
	message, _ := localizer.Localize(&i18n.LocalizeConfig{MessageID: code})
	return message
}

// MessageWithData returns the localized message with template data interpolation.
// Template data is used to fill placeholders in the message (e.g., "{{.Field}} is required").
func MessageWithData(localizer *i18n.Localizer, code string, data map[string]any) string {
	if localizer == nil || code == "" {
		return ""
	}
	message, _ := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    code,
		TemplateData: data,
	})
	return message
}

// MessageFromError extracts the code and template data from an error and returns the localized message.
// Falls back to CodeUndefined if the error is not an Error.
func MessageFromError(localizer *i18n.Localizer, err error) string {
	code := GetCode(err)
	if code == "" {
		code = CodeUndefined
	}
	data := GetTemplateData(err)
	if data != nil {
		return MessageWithData(localizer, code, data)
	}
	return Message(localizer, code)
}

// HTTPStatusCode returns the appropriate HTTP status code for an error.
func HTTPStatusCode(err error) int {
	return GetType(err).HTTPStatusCode()
}
