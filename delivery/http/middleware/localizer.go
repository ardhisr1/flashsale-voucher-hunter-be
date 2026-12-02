package middleware

import (
	"context"
	"goproject/pkg/httpresponse"
	"net/http"
	"strings"
)

// Localizer injects the localizer and language into request context.
func Localizer(localizer httpresponse.Localizer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			lang := parseAcceptLanguage(r.Header.Get("Accept-Language"))

			ctx := r.Context()
			ctx = context.WithValue(ctx, httpresponse.LanguageContextKey(), lang)
			ctx = httpresponse.WithLocalizer(ctx, localizer)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// parseAcceptLanguage extracts the primary language from Accept-Language header.
// Example: "en-US,en;q=0.9,id;q=0.8" returns "en"
func parseAcceptLanguage(header string) string {
	if header == "" {
		return "en"
	}

	// Get first language (the highest priority)
	parts := strings.Split(header, ",")
	if len(parts) == 0 {
		return "en"
	}

	// Remove quality value (e.g., "en-US;q=0.9" -> "en-US")
	lang := strings.TrimSpace(strings.Split(parts[0], ";")[0])

	// Extract base language (e.g., "en-US" -> "en")
	if idx := strings.Index(lang, "-"); idx > 0 {
		lang = lang[:idx]
	}

	return strings.ToLower(lang)
}
