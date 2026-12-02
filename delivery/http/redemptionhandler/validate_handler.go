package redemptionhandler

import (
	"context"
	"net/http"
	"strings"

	"goproject/application/usecase/redemption"
	"goproject/delivery/http/middleware"
	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/pkg/httpresponse"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

const (
	codeValidationCompleted = "VALIDATION_COMPLETED"
	msgValidateVoucher      = "Validate a voucher."
)

// ValidateRequest is the body for POST /api/v1/merchant/vouchers/validate.
type ValidateRequest struct {
	Code     string `json:"code"`
	OutletID string `json:"outletId"`
}

// ValidateData is the eligibility snapshot payload returned to the cashier.
type ValidateData struct {
	Eligible          bool                   `json:"eligible"`
	Reason            string                 `json:"reason"`
	Voucher           *redemption.VoucherDTO `json:"voucher"`
	MinTransactionIDR *int64                 `json:"minTransactionIdr"`
	ValidatedAt       string                 `json:"validatedAt"`
}

// NewValidateVoucherHandler creates the HTTP handler for
// POST /api/v1/merchant/vouchers/validate.
func NewValidateVoucherHandler(u redemption.UseCase, allowedOrigins []string) *httpmanager.Handler[ValidateRequest, httpresponse.Envelope[ValidateData]] {
	return httpmanager.NewHandler(http.MethodPost, func(ctx context.Context, req *ValidateRequest) (*httpresponse.Envelope[ValidateData], error) {
		if !middleware.IsTrustedOrigin(ctx, allowedOrigins) {
			return nil, httpresponse.NewDomainAPIError(ctx, domainerr.ErrForbidden)
		}

		var actorPtr *entity.Actor
		if actor, ok := middleware.ActorFromContext(ctx); ok {
			actorPtr = &actor
		}

		out, err := u.ValidateVoucher(ctx, redemption.ValidateInput{
			Actor:     actorPtr,
			Code:      strings.TrimSpace(req.Code),
			OutletID:  strings.TrimSpace(req.OutletID),
			RequestID: httpresponse.GetRequestID(ctx),
		})
		if err != nil {
			return nil, httpresponse.NewDomainAPIError(ctx, err)
		}

		return httpresponse.NewEnvelope(ctx, codeValidationCompleted, msgValidateVoucher, ValidateData{
			Eligible:          out.Eligible,
			Reason:            out.Reason,
			Voucher:           out.Voucher,
			MinTransactionIDR: out.MinTransactionIDR,
			ValidatedAt:       formatWIB(out.ValidatedAt),
		}, out.ValidatedAt), nil
	})
}
