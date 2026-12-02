package yourrepository

import (
	"context"
	"errors"

	"goproject/domain/entity"
	"goproject/domain/repository"

	"github.com/SALT-Indonesia/salt-pkg/logmanager"
	"gorm.io/gorm"
)

// yourModel is the GORM model for the your_table table.
type yourModel struct {
	ID        int64 `gorm:"primaryKey"`
	YourField int   `gorm:"column:your_field"`
}

func (yourModel) TableName() string {
	return "your_table"
}

// YourRepositoryGORM implements YourReadRepository using GORM.
type YourRepositoryGORM struct {
	DB *gorm.DB
}

func (r YourRepositoryGORM) FindByID(ctx context.Context, id int64) (*entity.YourEntity, error) {
	txn := logmanager.StartDatabaseSegment(
		logmanager.FromContext(ctx),
		logmanager.DatabaseSegment{
			Query: "SELECT * FROM your_table WHERE id = ?",
			Table: "your_table",
		})
	defer txn.End()

	var model yourModel
	result := r.DB.WithContext(ctx).Where("id = ?", id).First(&model)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, repository.ErrYourEntityNotFound
		}
		txn.NoticeError(result.Error)

		return nil, repository.ErrFetchYourEntity
	}

	return toYourEntity(&model), nil
}

func (r YourRepositoryGORM) Insert(ctx context.Context, e *entity.YourEntity) error {
	txn := logmanager.StartDatabaseSegment(
		logmanager.FromContext(ctx),
		logmanager.DatabaseSegment{
			Query: "INSERT INTO your_table",
			Table: "your_table",
		})
	defer txn.End()

	model := fromYourEntity(e)
	result := r.DB.WithContext(ctx).Create(&model)
	if result.Error != nil {
		txn.NoticeError(result.Error)

		return repository.ErrInsertYourEntity
	}

	e.ID = model.ID

	return nil
}

func toYourEntity(model *yourModel) *entity.YourEntity {
	return &entity.YourEntity{
		ID:        model.ID,
		YourField: model.YourField,
	}
}

func fromYourEntity(e *entity.YourEntity) *yourModel {
	return &yourModel{
		ID:        e.ID,
		YourField: e.YourField,
	}
}
