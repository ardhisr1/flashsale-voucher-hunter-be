package usecase

import (
	"context"

	"goproject/domain/entity"
	"goproject/domain/repository"
)

type SampleUseCase struct {
	YourReadRepository  repository.YourReadRepository
	YourWriteRepository repository.YourWriteRepository
}

func (u SampleUseCase) GetByID(ctx context.Context, id int64) (*entity.YourEntity, error) {
	result, err := u.YourReadRepository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (u SampleUseCase) Create(ctx context.Context, e *entity.YourEntity) error {
	if err := u.YourWriteRepository.Insert(ctx, e); err != nil {
		return err
	}

	return nil
}
