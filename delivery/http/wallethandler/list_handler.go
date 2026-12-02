package wallethandler

import (
	"context"
	"net/http"
	"strconv"

	"goproject/application/usecase/wallet"
	"goproject/delivery/http/middleware"
	"goproject/domain/domainerr"
	"goproject/pkg/httpresponse"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

const (
	codeVouchersFound = "VOUCHERS_FOUND"
	codeVouchersEmpty = "VOUCHERS_EMPTY"
	msgListVouchers   = "List customer vouchers."
	msgNoMatching     = "No matching records."
)

// ListRequest is an empty request marker for GET /api/v1/me/vouchers.
type ListRequest struct{}

// ListData is the paginated payload for GET /api/v1/me/vouchers.
type ListData struct {
	Items      []wallet.VoucherDTO `json:"items"`
	NextCursor *string             `json:"nextCursor"`
}

func parseListQuery(ctx context.Context) (wallet.ListQuery, error) {
	vals := middleware.QueryParamsFromContext(ctx)
	var query wallet.ListQuery

	if rawLimit := vals.Get("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil {
			return wallet.ListQuery{}, domainerr.ErrRequestInvalid
		}
		query.HasLimit = true
		query.Limit = parsed
	}

	query.Cursor = vals.Get("cursor")
	query.Status = vals.Get("status")

	if actor, ok := middleware.ActorFromContext(ctx); ok {
		query.Actor = &actor
	}
	return query, nil
}

// NewListMyVouchersHandler creates the HTTP handler for GET /api/v1/me/vouchers.
func NewListMyVouchersHandler(u wallet.UseCase) *httpmanager.Handler[ListRequest, httpresponse.Envelope[ListData]] {
	return httpmanager.NewHandler(http.MethodGet, func(ctx context.Context, _ *ListRequest) (*httpresponse.Envelope[ListData], error) {
		query, err := parseListQuery(ctx)
		if err != nil {
			return nil, httpresponse.NewDomainAPIError(ctx, err)
		}

		res, err := u.ListMyVouchers(ctx, query)
		if err != nil {
			return nil, httpresponse.NewDomainAPIError(ctx, err)
		}

		code := codeVouchersFound
		msg := msgListVouchers
		if len(res.Items) == 0 {
			code = codeVouchersEmpty
			msg = msgNoMatching
		}

		return httpresponse.NewEnvelope(ctx, code, msg, ListData{
			Items:      res.Items,
			NextCursor: res.NextCursor,
		}, res.ServerTime), nil
	})
}
