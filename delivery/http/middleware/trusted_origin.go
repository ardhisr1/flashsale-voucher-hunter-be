package middleware

import (
	"context"
	"strings"
)

// IsTrustedOrigin checks whether the request Origin header matches the configured allowlist.
func IsTrustedOrigin(ctx context.Context, allowedOrigins []string) bool {
	origin := strings.TrimSpace(OriginFromContext(ctx))
	if origin == "" {
		return false
	}
	for _, allowed := range allowedOrigins {
		clean := strings.TrimSpace(allowed)
		if clean == "*" || strings.EqualFold(clean, origin) {
			return true
		}
	}
	return false
}
