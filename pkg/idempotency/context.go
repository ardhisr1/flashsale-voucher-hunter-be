package idempotency

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DBTX is the minimal database contract shared by pgx pools, transactions, and pgxmock.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type dbKey struct{}

// WithDB stores the transaction-scoped database handle in context.
// The transaction manager injects the pgx.Tx so store calls join the caller transaction.
func WithDB(ctx context.Context, db DBTX) context.Context {
	return context.WithValue(ctx, dbKey{}, db)
}

// DBFromContext retrieves the database handle from context, falling back to the given default.
func DBFromContext(ctx context.Context, fallback DBTX) DBTX {
	if db, ok := ctx.Value(dbKey{}).(DBTX); ok {
		return db
	}
	return fallback
}
