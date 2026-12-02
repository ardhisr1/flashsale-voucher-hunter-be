package middleware

import (
	"context"
	"net/http"

	"goproject/domain/entity"
	"goproject/domain/repository"
	"goproject/pkg/errs"
	"goproject/pkg/httpresponse"
)

type userContextKey struct{}

// SessionAuth resolves the fvh_session cookie into an authenticated user and
// rejects the request with 401 UNAUTHENTICATED when the session is missing,
// unknown, or expired (VL01, MV01, MR01).
func SessionAuth(sessions repository.SessionReadRepository, cookieName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(cookieName)
			if err != nil || cookie.Value == "" {
				httpresponse.WriteError(r.Context(), w, errs.ErrUnauthenticated)
				return
			}

			user, _, err := sessions.FindActiveUserByToken(r.Context(), cookie.Value)
			if err != nil {
				httpresponse.WriteError(r.Context(), w, errs.ErrUnauthenticated)
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey{}, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserFromContext returns the authenticated user injected by SessionAuth.
// The second return value is false when no authenticated user is present.
func UserFromContext(ctx context.Context) (*entity.User, bool) {
	user, ok := ctx.Value(userContextKey{}).(*entity.User)
	return user, ok && user != nil
}
