package validation

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"

	"goproject/pkg/errs"
	"goproject/pkg/httpresponse"

	"github.com/go-playground/validator/v10"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	validate *validator.Validate
	once     sync.Once
)

// Init initializes the validator singleton.
// Should be called once at application startup.
func Init() {
	once.Do(func() {
		validate = validator.New()

		// Register function to get JSON tag name for field errors
		validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return fld.Name
			}
			return name
		})
	})
}

// Validate validates a struct and returns a ValidationError if validation fails.
// Returns nil if validation passes.
func Validate(ctx context.Context, s any) error {
	if validate == nil {
		Init()
	}

	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return errs.NewValidation(ErrValidationFailed.Value, err)
	}

	return NewValidationError(ctx, validationErrors)
}

// ValidateVar validates a single variable against a tag.
func ValidateVar(ctx context.Context, field any, tag string, fieldName string) error {
	if validate == nil {
		Init()
	}

	err := validate.Var(field, tag)
	if err == nil {
		return nil
	}

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return errs.NewValidation(ErrValidationFailed.Value, err)
	}

	// Override field name for single variable validation
	fieldErrors := make([]FieldError, 0, len(validationErrors))
	localizer := getLocalizer(ctx)

	for _, fe := range validationErrors {
		code := TagToErrorCode(fe.Tag())
		message := getLocalizedMessage(localizer, code, fieldName, fe)
		fieldErrors = append(fieldErrors, FieldError{
			Field:   fieldName,
			Code:    code,
			Message: message,
			Tag:     fe.Tag(),
			Value:   fe.Value(),
		})
	}

	return &ValidationError{
		Errors: fieldErrors,
	}
}

// NewValidationError creates a ValidationError from validator.ValidationErrors.
func NewValidationError(ctx context.Context, validationErrors validator.ValidationErrors) *ValidationError {
	localizer := getLocalizer(ctx)
	fieldErrors := make([]FieldError, 0, len(validationErrors))

	for _, fe := range validationErrors {
		code := TagToErrorCode(fe.Tag())
		message := getLocalizedMessage(localizer, code, fe.Field(), fe)
		fieldErrors = append(fieldErrors, FieldError{
			Field:   fe.Field(),
			Code:    code,
			Message: message,
			Tag:     fe.Tag(),
			Value:   fe.Value(),
		})
	}

	return &ValidationError{
		Errors: fieldErrors,
	}
}

// getLocalizer retrieves the localizer from context.
func getLocalizer(ctx context.Context) *i18n.Localizer {
	l, ok := ctx.Value(httpresponse.LocalizerContextKey()).(httpresponse.Localizer)
	if !ok {
		return nil
	}
	lang, _ := ctx.Value(httpresponse.LanguageContextKey()).(string)
	if lang == "id" {
		return l.ID
	}
	return l.EN
}

// getLocalizedMessage returns the localized error message for a validation error.
func getLocalizedMessage(localizer *i18n.Localizer, code, field string, fe validator.FieldError) string {
	if localizer == nil {
		return getDefaultMessage(code, field, fe)
	}

	templateData := map[string]any{
		"Field": field,
	}

	// Add additional template data based on tag
	if fe != nil {
		if fe.Param() != "" {
			templateData["Param"] = fe.Param()
		}
	}

	message, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    code,
		TemplateData: templateData,
	})
	if err != nil || message == "" {
		return getDefaultMessage(code, field, fe)
	}
	return message
}

// getDefaultMessage returns a default English message for a validation error.
func getDefaultMessage(code, field string, fe validator.FieldError) string {
	switch code {
	case ErrRequired.Value:
		return field + " is required"
	case ErrEmail.Value:
		return field + " must be a valid email address"
	case ErrMin.Value:
		if fe != nil {
			return field + " must be at least " + fe.Param()
		}
		return field + " is too short"
	case ErrMax.Value:
		if fe != nil {
			return field + " must be at most " + fe.Param()
		}
		return field + " is too long"
	case ErrLen.Value:
		if fe != nil {
			return field + " must be exactly " + fe.Param() + " characters"
		}
		return field + " has invalid length"
	case ErrNumeric.Value:
		return field + " must be a number"
	case ErrAlpha.Value:
		return field + " must contain only letters"
	case ErrAlphaNum.Value:
		return field + " must contain only letters and numbers"
	case ErrURL.Value:
		return field + " must be a valid URL"
	case ErrUUID.Value:
		return field + " must be a valid UUID"
	case ErrGT.Value:
		if fe != nil {
			return field + " must be greater than " + fe.Param()
		}
		return field + " is too small"
	case ErrGTE.Value:
		if fe != nil {
			return field + " must be greater than or equal to " + fe.Param()
		}
		return field + " is too small"
	case ErrLT.Value:
		if fe != nil {
			return field + " must be less than " + fe.Param()
		}
		return field + " is too large"
	case ErrLTE.Value:
		if fe != nil {
			return field + " must be less than or equal to " + fe.Param()
		}
		return field + " is too large"
	case ErrOneOf.Value:
		if fe != nil {
			return field + " must be one of: " + fe.Param()
		}
		return field + " has an invalid value"
	default:
		return field + " is invalid"
	}
}
