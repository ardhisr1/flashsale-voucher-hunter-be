package yourrepository

import (
	"context"
	"errors"

	"goproject/domain/entity"
	"goproject/domain/repository"

	"github.com/SALT-Indonesia/salt-pkg/logmanager"
	"github.com/jackc/pgx/v5"
)

type PgxIface interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Close()
}

type YourRepositoryPGSQL struct {
	Pool PgxIface
}

func (r YourRepositoryPGSQL) FindByID(ctx context.Context, id int64) (*entity.YourEntity, error) {
	query := `SELECT id, your_field FROM your_table WHERE id = $1`

	txn := logmanager.StartDatabaseSegment(
		logmanager.FromContext(ctx),
		logmanager.DatabaseSegment{
			Query: query,
			Table: "your_table",
		})
	defer txn.End()

	var result entity.YourEntity
	err := r.Pool.QueryRow(ctx, query, id).Scan(
		&result.ID,
		&result.YourField,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrYourEntityNotFound
		}
		txn.NoticeError(err)

		return nil, repository.ErrFetchYourEntity
	}

	return &result, nil
}

func (r YourRepositoryPGSQL) Insert(ctx context.Context, e *entity.YourEntity) error {
	query := `INSERT INTO your_table(your_field) VALUES($1) RETURNING id`

	txn := logmanager.StartDatabaseSegment(
		logmanager.FromContext(ctx),
		logmanager.DatabaseSegment{
			Query: query,
			Table: "your_table",
		})
	defer txn.End()

	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		txn.NoticeError(err)

		return repository.ErrInsertYourEntity
	}

	err = tx.QueryRow(ctx, query, e.YourField).Scan(&e.ID)
	if err != nil {
		_ = tx.Rollback(ctx)
		txn.NoticeError(err)

		return repository.ErrInsertYourEntity
	}

	if err = tx.Commit(ctx); err != nil {
		txn.NoticeError(err)

		return repository.ErrInsertYourEntity
	}

	return nil
}
