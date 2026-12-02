package samplehandler

import (
	"context"
	"net/http"

	"goproject/application/usecase"
	"goproject/domain/entity"
	"goproject/pkg/httpresponse"
	"goproject/pkg/validation"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

type CreateRequest struct {
	YourField int    `json:"your_field" validate:"required,gte=1"`
	Email     string `json:"email" validate:"required,email"`
}

type CreateResponse struct {
	Status string             `json:"status"`
	Data   *entity.YourEntity `json:"data,omitempty"`
}

func NewCreateHandler(u usecase.SampleUseCase) *httpmanager.Handler[CreateRequest, CreateResponse] {
	return httpmanager.NewHandler(http.MethodPost, func(ctx context.Context, req *CreateRequest) (*CreateResponse, error) {
		if err := validation.Validate(ctx, req); err != nil {
			return nil, httpresponse.NewError(ctx, err)
		}

		e := &entity.YourEntity{
			YourField: req.YourField,
		}

		err := u.Create(ctx, e)
		if err != nil {
			return nil, httpresponse.NewError(ctx, err)
		}

		return &CreateResponse{
			Status: "success",
			Data:   e,
		}, nil
	})
}
