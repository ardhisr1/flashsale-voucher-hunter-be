package wallet

import (
	"context"
	"strings"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/repository"
	"goproject/pkg/pagination"
)

const (
	defaultLimit = 20
	minLimit     = 1
	maxLimit     = 100
)

// ListQuery carries the boundary fields of a wallet listing request.
type ListQuery struct {
	Actor    *entity.Actor
	Limit    int
	HasLimit bool
	Cursor   string
	Status   string
}

// VoucherDTO represents a wallet voucher payload per api/customer-voucher-listing.md
// (no secret code/QR is ever exposed, VL09).
type VoucherDTO struct {
	ID            string  `json:"id"`
	CampaignID    string  `json:"campaignId"`
	CampaignTitle string  `json:"campaignTitle"`
	MerchantName  string  `json:"merchantName"`
	Status        string  `json:"status"`
	ClaimedAt     string  `json:"claimedAt"`
	ExpiresAt     string  `json:"expiresAt"`
	RedeemedAt    *string `json:"redeemedAt"`
}

// Output represents one wallet page at a server snapshot.
type Output struct {
	Items      []VoucherDTO
	NextCursor *string
	ServerTime time.Time
}

// UseCase orchestrates the customer voucher wallet listing.
type UseCase struct {
	WalletRepository repository.WalletRepository
}

func formatWIB(t time.Time) string {
	wib := time.FixedZone("WIB", 7*3600)
	return t.In(wib).Format(time.RFC3339)
}

func validateQuery(q ListQuery) (int, *enum.VoucherStatus, *pagination.Cursor, error) {
	if q.Actor == nil || strings.TrimSpace(q.Actor.UserID) == "" {
		return 0, nil, nil, domainerr.ErrUnauthenticated
	}
	if q.Actor.Role != enum.RoleCustomer {
		return 0, nil, nil, domainerr.ErrForbidden
	}

	limit := defaultLimit
	if q.HasLimit && (q.Limit < minLimit || q.Limit > maxLimit) {
		return 0, nil, nil, domainerr.ErrRequestInvalid
	}

	var status *enum.VoucherStatus
	if raw := strings.TrimSpace(q.Status); raw != "" {
		parsed, ok := enum.ParseVoucherStatus(raw)
		if !ok {
			return 0, nil, nil, domainerr.ErrRequestInvalid
		}
		status = &parsed
	}

	var cursor *pagination.Cursor
	if raw := strings.TrimSpace(q.Cursor); raw != "" {
		parsed, err := pagination.DecodeCursor(raw)
		if err != nil {
			return 0, nil, nil, domainerr.ErrRequestInvalid
		}
		cursor = &parsed
	}

	return limit, status, cursor, nil
}

// ListMyVouchers enforces auth/input rules and returns one page of the caller's wallet.
func (u UseCase) ListMyVouchers(ctx context.Context, q ListQuery) (Output, error) {
	limit, status, cursor, err := validateQuery(q)
	if err != nil {
		return Output{}, err
	}

	filter := repository.WalletFilter{CustomerID: q.Actor.UserID, Status: status, Limit: limit}
	if cursor != nil {
		filter.CursorTimestamp = &cursor.Timestamp
		filter.CursorID = cursor.ID
	}

	res, err := u.WalletRepository.ListByCustomer(ctx, filter)
	if err != nil {
		return Output{}, err
	}

	items := make([]VoucherDTO, 0, len(res.Items))
	for _, v := range res.Items {
		var redeemedAt *string
		if v.RedeemedAt != nil {
			formatted := formatWIB(*v.RedeemedAt)
			redeemedAt = &formatted
		}
		items = append(items, VoucherDTO{
			ID:            v.ID,
			CampaignID:    v.CampaignID,
			CampaignTitle: v.CampaignTitle,
			MerchantName:  v.MerchantName,
			Status:        string(v.EffectiveStatus(res.ServerTime)),
			ClaimedAt:     formatWIB(v.ClaimedAt),
			ExpiresAt:     formatWIB(v.ExpiresAt),
			RedeemedAt:    redeemedAt,
		})
	}

	return Output{
		Items:      items,
		NextCursor: res.NextCursor,
		ServerTime: res.ServerTime,
	}, nil
}
