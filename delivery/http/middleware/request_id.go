package middleware

import (
	"net/http"

	"goproject/pkg/httpresponse"

	"github.com/google/uuid"
)

const maxRequestIDLength = 128

// RequestID resolves the correlation request ID for every request.
// An incoming X-Request-ID header is honored (bounded to 128 chars);
// otherwise a new UUID is generated. The ID is stored in context for the
// response envelope and echoed back via the X-Request-ID response header.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" || len(requestID) > maxRequestIDLength {
			requestID = uuid.NewString()
		}

		w.Header().Set("X-Request-ID", requestID)

		ctx := httpresponse.WithRequestID(r.Context(), requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
