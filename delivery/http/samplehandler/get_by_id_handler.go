package samplehandler

import (
	"context"
	"net/http"
	"strconv"

	"goproject/application/usecase"
	"goproject/domain/entity"
	"goproject/pkg/httpresponse"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

type GetByIDRequest struct{}

type GetByIDResponse struct {
	Status string             `json:"status"`
	Data   *entity.YourEntity `json:"data,omitempty"`
}

func NewGetByIDHandler(u usecase.SampleUseCase) *httpmanager.Handler[GetByIDRequest, GetByIDResponse] {
	return httpmanager.NewHandler(http.MethodGet, func(ctx context.Context, req *GetByIDRequest) (*GetByIDResponse, error) {
		pathParams := httpmanager.GetPathParams(ctx)
		idStr := pathParams["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			return nil, httpresponse.NewError(ctx, err)
		}

		result, err := u.GetByID(ctx, id)
		if err != nil {
			return nil, httpresponse.NewError(ctx, err)
		}

		return &GetByIDResponse{
			Status: "success",
			Data:   result,
		}, nil
	})
}
