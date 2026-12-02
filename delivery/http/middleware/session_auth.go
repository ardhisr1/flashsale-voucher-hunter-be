package middleware

import (
	"context"
	"net/http"
	"strings"

	"goproject/domain/entity"
	"goproject/domain/enum"

	"github.com/jackc/pgx/v5/pgxpool"
)

const SessionCookieName = "fvh_session"

type actorCtxKey struct{}

// SessionAuth resolves the fvh_session cookie against PostgreSQL sessions/users tables
// and attaches an authenticated Actor to the context when present and valid.
// Endpoints remain responsible for requiring authentication or specific roles.
func SessionAuth(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || strings.TrimSpace(cookie.Value) == "" || pool == nil {
				next.ServeHTTP(w, r)
				return
			}

			const querySQL = `
				SELECT u.id, u.role
				FROM sessions s
				JOIN users u ON u.id = s.user_id
				WHERE s.token = $1 AND s.expires_at > clock_timestamp()`

			var (
				userID string
				role   string
			)
			if err := pool.QueryRow(r.Context(), querySQL, strings.TrimSpace(cookie.Value)).Scan(&userID, &role); err != nil {
				next.ServeHTTP(w, r)
				return
			}

			actor := entity.Actor{
				UserID: userID,
				Role:   enum.Role(role),
			}
			ctx := context.WithValue(r.Context(), actorCtxKey{}, actor)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ActorFromContext retrieves the authenticated Actor from context if present.
func ActorFromContext(ctx context.Context) (entity.Actor, bool) {
	actor, ok := ctx.Value(actorCtxKey{}).(entity.Actor)
	return actor, ok
}
