package httpresponse

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"goproject/pkg/errs"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

const retryAfterSeconds = "2"

// jakartaZone is the fixed UTC+7 offset used for serverTime timestamps.
var jakartaZone = time.FixedZone("WIB", 7*60*60)

// Envelope is the JSON response contract defined by the api/*.md specifications:
// {"code": "...", "message": "...", "data": ..., "requestId": "...", "serverTime": "..."}
type Envelope struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
	RequestID  string `json:"requestId"`
	ServerTime string `json:"serverTime"`
}

// Localizer holds language-specific localizers.
type Localizer struct {
	EN *i18n.Localizer
	ID *i18n.Localizer
}

// FieldErrorInfo represents a single field validation error info.
type FieldErrorInfo struct {
	Field   string
	Code    string
	Message string
}

type languageKey struct{}
type localizerKey struct{}
type requestIDKey struct{}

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

// WithRequestID stores the correlation request ID in context.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, requestID)
}

// RequestIDFromContext retrieves the correlation request ID from context.
// Returns an empty string when the middleware did not set one.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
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

// NewEnvelope builds a contract envelope with the request correlation ID and server snapshot time.
func NewEnvelope(ctx context.Context, code, message string, data any) Envelope {
	return Envelope{
		Code:       code,
		Message:    message,
		Data:       data,
		RequestID:  RequestIDFromContext(ctx),
		ServerTime: time.Now().In(jakartaZone).Format(time.RFC3339),
	}
}

// WriteJSON serializes the envelope with the given HTTP status code.
func WriteJSON(ctx context.Context, w http.ResponseWriter, statusCode int, env Envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(env)
}

// WriteEnvelope builds and writes a success envelope with the given business code.
func WriteEnvelope(ctx context.Context, w http.ResponseWriter, statusCode int, code, message string, data any) {
	WriteJSON(ctx, w, statusCode, NewEnvelope(ctx, code, message, data))
}

// WriteError maps an error to the contract error envelope.
// Business/validation errors become 4xx; technical errors become 5xx.
// Rate limited and unavailable outcomes include the Retry-After header.
func WriteError(ctx context.Context, w http.ResponseWriter, err error) {
	statusCode := errs.HTTPStatusCode(err)
	code := errs.GetCode(err)
	if code == "" {
		code = errs.CodeUndefined
	}

	if _, ok := err.(interface{ GetFieldErrors() []FieldErrorInfo }); ok {
		statusCode = http.StatusBadRequest
		code = errs.ErrRequestInvalid.Value
	}

	message := errs.MessageFromError(getLocalizer(ctx), err)
	if message == "" {
		message = errs.Message(getLocalizer(ctx), errs.CodeUndefined)
	}

	if statusCode == http.StatusTooManyRequests || statusCode == http.StatusServiceUnavailable {
		w.Header().Set("Retry-After", retryAfterSeconds)
	}

	WriteEnvelope(ctx, w, statusCode, code, message, nil)
}

// WriteCustomError writes an error envelope with an explicit status, code and message.
// Used for replayed stored outcomes where the original business result must be preserved.
func WriteCustomError(ctx context.Context, w http.ResponseWriter, statusCode int, code, message string) {
	if statusCode == http.StatusTooManyRequests || statusCode == http.StatusServiceUnavailable {
		w.Header().Set("Retry-After", retryAfterSeconds)
	}
	WriteEnvelope(ctx, w, statusCode, code, message, nil)
}
