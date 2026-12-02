package middleware

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"goproject/pkg/httpresponse"

	"github.com/google/uuid"
)

const (
	headerRequestID      = "X-Request-Id"
	headerIdempotencyKey = "Idempotency-Key"
	headerOrigin         = "Origin"
)

type queryParamsKey struct{}
type idempotencyKeyCtxKey struct{}
type originCtxKey struct{}

type statusWriter struct {
	http.ResponseWriter
	override *int
	wrote    bool
}

func (w *statusWriter) WriteHeader(code int) {
	if w.wrote {
		return
	}
	w.wrote = true
	if code == http.StatusOK && w.override != nil && *w.override != 0 {
		code = *w.override
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

// RequestContext captures requestId, query parameters, Origin, Idempotency-Key,
// and supports overriding 200 OK status codes (e.g., 201 Created).
func RequestContext() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := strings.TrimSpace(r.Header.Get(headerRequestID))
			if reqID == "" {
				reqID = "req-" + uuid.NewString()
			}

			var statusOverride int
			ctx := r.Context()
			ctx = context.WithValue(ctx, httpresponse.RequestIDContextKey(), reqID)
			ctx = httpresponse.WithStatusOverride(ctx, &statusOverride)
			ctx = context.WithValue(ctx, queryParamsKey{}, r.URL.Query())
			ctx = context.WithValue(ctx, idempotencyKeyCtxKey{}, r.Header.Get(headerIdempotencyKey))
			ctx = context.WithValue(ctx, originCtxKey{}, r.Header.Get(headerOrigin))

			sw := &statusWriter{
				ResponseWriter: w,
				override:       &statusOverride,
			}
			next.ServeHTTP(sw, r.WithContext(ctx))
		})
	}
}

// QueryParamsFromContext returns the parsed URL query values from context.
func QueryParamsFromContext(ctx context.Context) url.Values {
	if q, ok := ctx.Value(queryParamsKey{}).(url.Values); ok {
		return q
	}
	return url.Values{}
}

// IdempotencyKeyFromContext returns the raw Idempotency-Key header from context.
func IdempotencyKeyFromContext(ctx context.Context) string {
	if k, ok := ctx.Value(idempotencyKeyCtxKey{}).(string); ok {
		return k
	}
	return ""
}

// OriginFromContext returns the raw Origin header from context.
func OriginFromContext(ctx context.Context) string {
	if o, ok := ctx.Value(originCtxKey{}).(string); ok {
		return o
	}
	return ""
}
