package httpresponse

import (
	"context"
	"errors"

	"goproject/domain/domainerr"
	"goproject/pkg/errs"

	"github.com/SALT-Indonesia/salt-pkg/httpmanager"
)

type domainErrMapping struct {
	target error
	code   errs.CodeError
}

var domainErrMappings = []domainErrMapping{
	{target: domainerr.ErrRequestInvalid, code: errs.ErrRequestInvalid},
	{target: domainerr.ErrUnauthenticated, code: errs.ErrUnauthenticated},
	{target: domainerr.ErrForbidden, code: errs.ErrForbidden},
	{target: domainerr.ErrResourceNotFound, code: errs.ErrResourceNotFound},
	{target: domainerr.ErrCampaignNotLive, code: errs.ErrCampaignNotLive},
	{target: domainerr.ErrSoldOut, code: errs.ErrSoldOut},
	{target: domainerr.ErrClaimLimitReached, code: errs.ErrClaimLimitReached},
	{target: domainerr.ErrIdempotencyConflict, code: errs.ErrIdempotencyConflict},
	{target: domainerr.ErrRequestInProgress, code: errs.ErrRequestInProgress},
	{target: domainerr.ErrAlreadyRedeemed, code: errs.ErrAlreadyRedeemed},
	{target: domainerr.ErrVoucherExpired, code: errs.ErrVoucherExpired},
	{target: domainerr.ErrBelowMinimum, code: errs.ErrBelowMinimum},
}

// NewDomainAPIError translates a domain sentinel error into an API contract ResponseError.
func NewDomainAPIError(ctx context.Context, err error) *httpmanager.ResponseError[APIErrorBody] {
	for _, m := range domainErrMappings {
		if errors.Is(err, m.target) {
			return NewAPIError(ctx, m.code)
		}
	}
	return NewAPIError(ctx, errs.ErrServerError.Wrap(err))
}
