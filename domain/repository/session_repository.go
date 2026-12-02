package repository

import (
	"context"

	"goproject/domain/entity"
	"goproject/pkg/errs"
)

var (
	ErrSessionNotFound = errs.ErrUnauthenticated
	ErrFetchSession    = errs.CodeError{Value: "FAILED_FETCH_SESSION", Type: errs.Technical}
)

// SessionReadRepository defines read access to active login sessions.
type SessionReadRepository interface {
	// FindActiveUserByToken resolves the user bound to a still-valid session token.
	// Returns an error wrapping ErrSessionNotFound when the token is unknown or expired.
	FindActiveUserByToken(ctx context.Context, token string) (*entity.User, *entity.Session, error)
}
