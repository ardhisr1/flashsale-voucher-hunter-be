package httpresponse

import (
	"context"
	"net/http"
	"time"

	"goproject/pkg/errs"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

// Envelope represents the standard API JSON response format defined in api/*.md.
type Envelope[T any] struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Data       T      `json:"data"`
	RequestID  string `json:"requestId"`
	ServerTime string `json:"serverTime"`
}

// APIErrorBody is the error response envelope with data always null.
type APIErrorBody struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
	RequestID  string `json:"requestId"`
	ServerTime string `json:"serverTime"`
}

type requestIDKey struct{}
type statusOverrideKey struct{}

// RequestIDContextKey returns the context key for the correlation request ID.
func RequestIDContextKey() any {
	return requestIDKey{}
}

// WithStatusOverride stores a mutable HTTP status code pointer in context for response middleware.
func WithStatusOverride(ctx context.Context, status *int) context.Context {
	return context.WithValue(ctx, statusOverrideKey{}, status)
}

// SetStatusCode overrides the HTTP response status code (e.g., 201 Created).
func SetStatusCode(ctx context.Context, statusCode int) {
	ptr, ok := ctx.Value(statusOverrideKey{}).(*int)
	if ok && ptr != nil {
		*ptr = statusCode
	}
}

// GetRequestID extracts the request ID from context or returns a default placeholder.
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok && id != "" {
		return id
	}
	return "req-unknown"
}

// FormatServerTime formats a timestamp in RFC3339 using Asia/Jakarta (+07:00) offset when available.
func FormatServerTime(t time.Time) string {
	wib := time.FixedZone("WIB", 7*3600)
	if t.IsZero() {
		t = time.Now()
	}
	return t.In(wib).Format(time.RFC3339)
}

// NewEnvelope builds a success Envelope conforming to api/*.md.
func NewEnvelope[T any](ctx context.Context, code, message string, data T, serverTime time.Time) *Envelope[T] {
	return &Envelope[T]{
		Code:       code,
		Message:    message,
		Data:       data,
		RequestID:  GetRequestID(ctx),
		ServerTime: FormatServerTime(serverTime),
	}
}

// NewAPIError maps an application/domain error to an httpmanager.ResponseError using api/*.md envelope.
func NewAPIError(ctx context.Context, err error) *httpmanager.ResponseError[APIErrorBody] {
	statusCode := errs.HTTPStatusCode(err)
	code := errs.GetCode(err)
	if code == "" || errs.IsTechnical(err) {
		if code != errs.ErrTemporarilyUnavailable.Value {
			code = errs.ErrServerError.Value
			statusCode = http.StatusInternalServerError
		}
	}

	msg := errs.MessageFromError(getLocalizer(ctx), err)
	if msg == "" {
		msg = defaultAPIMessage(code)
	}

	return &httpmanager.ResponseError[APIErrorBody]{
		Err:        err,
		StatusCode: statusCode,
		Body: APIErrorBody{
			Code:       code,
			Message:    msg,
			Data:       nil,
			RequestID:  GetRequestID(ctx),
			ServerTime: FormatServerTime(time.Now()),
		},
	}
}

func defaultAPIMessage(code string) string {
	switch code {
	case errs.ErrRequestInvalid.Value:
		return "Request fields or headers are invalid."
	case errs.ErrUnauthenticated.Value:
		return "Sign in to continue."
	case errs.ErrForbidden.Value:
		return "This action is outside your access scope."
	case errs.ErrResourceNotFound.Value:
		return "Resource not found."
	case errs.ErrCampaignNotLive.Value:
		return "Campaign is not open for claims."
	case errs.ErrSoldOut.Value:
		return "All vouchers have been issued."
	case errs.ErrClaimLimitReached.Value:
		return "Customer issuance limit reached."
	case errs.ErrIdempotencyConflict.Value:
		return "Key was used with a different request."
	case errs.ErrRequestInProgress.Value:
		return "Request is still being processed; retry with the same key."
	case errs.ErrAlreadyRedeemed.Value:
		return "Voucher has already been redeemed."
	case errs.ErrVoucherExpired.Value:
		return "Voucher has expired."
	case errs.ErrBelowMinimum.Value:
		return "Bill amount is below the campaign minimum."
	case errs.ErrRateLimited.Value:
		return "Too many requests; retry after the indicated delay."
	case errs.ErrTemporarilyUnavailable.Value:
		return "The service is temporarily unavailable."
	default:
		return "An unexpected error occurred."
	}
}
