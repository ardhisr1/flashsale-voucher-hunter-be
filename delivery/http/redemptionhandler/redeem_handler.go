package redemptionhandler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"goproject/application/usecase/redemption"
	"goproject/delivery/http/middleware"
	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/pkg/httpresponse"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

const (
	codeRedeemed          = "REDEEMED"
	codeRedemptionReplay  = "REDEMPTION_REPLAYED"
	msgRedeemVoucher      = "Redeem a voucher."
	statusCreatedRedeemed = http.StatusCreated
)

// RedeemRequest is the body for POST /api/v1/merchant/vouchers/{voucherId}/redeem.
type RedeemRequest struct {
	OutletID      string `json:"outletId"`
	BillAmountIDR int64  `json:"billAmountIdr"`
}

// RedemptionData is the redemption payload per api/merchant-redemtion.md.
type RedemptionData struct {
	ID            string `json:"id"`
	VoucherID     string `json:"voucherId"`
	OutletID      string `json:"outletId"`
	StaffID       string `json:"staffId"`
	BillAmountIDR int64  `json:"billAmountIdr"`
	RedeemedAt    string `json:"redeemedAt"`
}

// NewRedeemVoucherHandler creates the HTTP handler for
// POST /api/v1/merchant/vouchers/{voucherId}/redeem.
func NewRedeemVoucherHandler(u redemption.UseCase, allowedOrigins []string) *httpmanager.Handler[RedeemRequest, httpresponse.Envelope[RedemptionData]] {
	return httpmanager.NewHandler(http.MethodPost, func(ctx context.Context, req *RedeemRequest) (*httpresponse.Envelope[RedemptionData], error) {
		if !middleware.IsTrustedOrigin(ctx, allowedOrigins) {
			return nil, httpresponse.NewDomainAPIError(ctx, domainerr.ErrForbidden)
		}

		var actorPtr *entity.Actor
		if actor, ok := middleware.ActorFromContext(ctx); ok {
			actorPtr = &actor
		}

		out, err := u.RedeemVoucher(ctx, redemption.RedeemInput{
			Actor:          actorPtr,
			VoucherID:      httpmanager.GetPathParams(ctx)["voucherId"],
			OutletID:       strings.TrimSpace(req.OutletID),
			BillAmountIDR:  req.BillAmountIDR,
			IdempotencyKey: middleware.IdempotencyKeyFromContext(ctx),
			RequestID:      httpresponse.GetRequestID(ctx),
		})
		if err != nil {
			return nil, httpresponse.NewDomainAPIError(ctx, err)
		}

		code := codeRedeemed
		if out.Replayed {
			code = codeRedemptionReplay
		} else {
			httpresponse.SetStatusCode(ctx, statusCreatedRedeemed)
		}

		return httpresponse.NewEnvelope(ctx, code, msgRedeemVoucher, RedemptionData{
			ID:            out.Redemption.ID,
			VoucherID:     out.Redemption.VoucherID,
			OutletID:      out.Redemption.OutletID,
			StaffID:       out.Redemption.StaffID,
			BillAmountIDR: out.Redemption.BillAmountIDR,
			RedeemedAt:    out.Redemption.RedeemedAt,
		}, out.ServerTime), nil
	})
}

func formatWIB(t time.Time) string {
	wib := time.FixedZone("WIB", 7*3600)
	return t.In(wib).Format(time.RFC3339)
}
