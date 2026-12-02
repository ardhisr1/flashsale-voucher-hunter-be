package repository

import (
	"context"

	"goproject/domain/entity"
	"goproject/pkg/errs"
)

var (
	ErrYourEntityNotFound = errs.ErrYourEntityNotFound
	ErrFetchYourEntity    = errs.ErrFetchYourEntity
	ErrInsertYourEntity   = errs.ErrInsertYourEntity
)

// YourReadRepository defines read operations for your_table.
type YourReadRepository interface {
	FindByID(ctx context.Context, id int64) (*entity.YourEntity, error)
}

// YourWriteRepository defines write operations for your_table.
type YourWriteRepository interface {
	Insert(ctx context.Context, entity *entity.YourEntity) error
}
