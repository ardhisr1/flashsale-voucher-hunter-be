package cataloghandler

import (
	"context"
	"net/http"
	"strconv"

	"goproject/application/usecase/catalog"
	"goproject/delivery/http/middleware"
	"goproject/domain/domainerr"
	"goproject/pkg/httpresponse"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

const (
	codeCampaignsFound = "CAMPAIGNS_FOUND"
	codeCampaignsEmpty = "CAMPAIGNS_EMPTY"
	msgListCampaigns   = "List promotions."
	msgNoMatching      = "No matching records."
)

// ListRequest is an empty request marker for GET /api/v1/campaigns.
type ListRequest struct{}

// ListData is the paginated payload for GET /api/v1/campaigns.
type ListData struct {
	Items      []catalog.CampaignDTO `json:"items"`
	NextCursor *string               `json:"nextCursor"`
}

func parseListQuery(ctx context.Context) (catalog.ListQuery, error) {
	vals := middleware.QueryParamsFromContext(ctx)
	var query catalog.ListQuery

	if rawLimit := vals.Get("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil {
			return catalog.ListQuery{}, domainerr.ErrRequestInvalid
		}
		query.HasLimit = true
		query.Limit = parsed
	}

	query.Cursor = vals.Get("cursor")
	query.Query = vals.Get("q")
	query.Category = vals.Get("category")
	query.MerchantID = vals.Get("merchantId")
	query.Location = vals.Get("location")
	query.Availability = vals.Get("availability")
	query.Sort = vals.Get("sort")
	return query, nil
}

// NewListCampaignsHandler creates the HTTP handler for GET /api/v1/campaigns.
func NewListCampaignsHandler(u catalog.UseCase) *httpmanager.Handler[ListRequest, httpresponse.Envelope[ListData]] {
	return httpmanager.NewHandler(http.MethodGet, func(ctx context.Context, _ *ListRequest) (*httpresponse.Envelope[ListData], error) {
		query, err := parseListQuery(ctx)
		if err != nil {
			return nil, httpresponse.NewDomainAPIError(ctx, err)
		}

		res, err := u.ListCampaigns(ctx, query)
		if err != nil {
			return nil, httpresponse.NewDomainAPIError(ctx, err)
		}

		code := codeCampaignsFound
		msg := msgListCampaigns
		if len(res.Items) == 0 {
			code = codeCampaignsEmpty
			msg = msgNoMatching
		}

		return httpresponse.NewEnvelope(ctx, code, msg, ListData{
			Items:      res.Items,
			NextCursor: res.NextCursor,
		}, res.ServerTime), nil
	})
}
