package claimhandler

import (
	"context"
	"net/http"

	"goproject/application/usecase/claim"
	"goproject/delivery/http/middleware"
	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/pkg/httpresponse"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

const (
	codeClaimCreated  = "CLAIM_CREATED"
	codeClaimReplayed = "CLAIM_REPLAYED"
	msgClaimVoucher   = "Claim a voucher."
)

// ClaimRequest is an empty request marker for POST /api/v1/campaigns/{campaignId}/claims.
type ClaimRequest struct{}

// NewClaimVoucherHandler creates the HTTP handler for POST /api/v1/campaigns/{campaignId}/claims.
func NewClaimVoucherHandler(u claim.UseCase, allowedOrigins []string) *httpmanager.Handler[ClaimRequest, httpresponse.Envelope[claim.VoucherDTO]] {
	return httpmanager.NewHandler(http.MethodPost, func(ctx context.Context, _ *ClaimRequest) (*httpresponse.Envelope[claim.VoucherDTO], error) {
		if !middleware.IsTrustedOrigin(ctx, allowedOrigins) {
			return nil, httpresponse.NewDomainAPIError(ctx, domainerr.ErrForbidden)
		}

		var actorPtr *entity.Actor
		if actor, ok := middleware.ActorFromContext(ctx); ok {
			actorPtr = &actor
		}

		out, err := u.ClaimVoucher(ctx, claim.Input{
			Actor:          actorPtr,
			CampaignID:     httpmanager.GetPathParams(ctx)["campaignId"],
			IdempotencyKey: middleware.IdempotencyKeyFromContext(ctx),
			RequestID:      httpresponse.GetRequestID(ctx),
		})
		if err != nil {
			return nil, httpresponse.NewDomainAPIError(ctx, err)
		}

		code := codeClaimCreated
		if out.Replayed {
			code = codeClaimReplayed
		} else {
			httpresponse.SetStatusCode(ctx, http.StatusCreated)
		}

		return httpresponse.NewEnvelope(ctx, code, msgClaimVoucher, out.Voucher, out.ServerTime), nil
	})
}
