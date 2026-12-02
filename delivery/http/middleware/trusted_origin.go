package middleware

import (
	"net/http"

	"goproject/pkg/errs"
	"goproject/pkg/httpresponse"
)

// TrustedOrigin enforces the trusted Origin gate for JSON mutations (MR19, MV13).
// The Origin header must be present and match one of the allowed origins;
// otherwise the request is rejected with 403 FORBIDDEN.
func TrustedOrigin(allowed []string) func(http.Handler) http.Handler {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, origin := range allowed {
		allowedSet[origin] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if _, ok := allowedSet[origin]; !ok {
				httpresponse.WriteError(r.Context(), w, errs.ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
