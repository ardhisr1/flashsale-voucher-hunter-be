package cataloghandler

import (
	"context"
	"net/http"

	"goproject/application/usecase/catalog"
	"goproject/pkg/httpresponse"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

const (
	codeCampaignFound = "CAMPAIGN_FOUND"
	msgReadCampaign   = "Read a promotion."
)

// DetailRequest is an empty request marker for GET /api/v1/campaigns/{campaignId}.
type DetailRequest struct{}

// NewGetCampaignHandler creates the HTTP handler for GET /api/v1/campaigns/{campaignId}.
func NewGetCampaignHandler(u catalog.UseCase) *httpmanager.Handler[DetailRequest, httpresponse.Envelope[catalog.CampaignDTO]] {
	return httpmanager.NewHandler(http.MethodGet, func(ctx context.Context, _ *DetailRequest) (*httpresponse.Envelope[catalog.CampaignDTO], error) {
		campaignID := httpmanager.GetPathParams(ctx)["campaignId"]
		dto, serverTime, err := u.GetCampaign(ctx, campaignID)
		if err != nil {
			return nil, httpresponse.NewDomainAPIError(ctx, err)
		}

		return httpresponse.NewEnvelope(ctx, codeCampaignFound, msgReadCampaign, dto, serverTime), nil
	})
}
