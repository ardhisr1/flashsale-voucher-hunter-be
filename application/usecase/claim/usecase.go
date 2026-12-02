package claim

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/repository"
)

const (
	minIdempotencyKeyLen = 16
	maxIdempotencyKeyLen = 128
	maxCampaignIDLen     = 80
)

// Input carries validated boundary fields for a voucher claim request.
type Input struct {
	Actor          *entity.Actor
	CampaignID     string
	IdempotencyKey string
	RequestID      string
}

// VoucherDTO represents the voucher payload in api/voucher-claims.md (without secret code/QR).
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

// Output represents the committed claim result and whether it was replayed.
type Output struct {
	Voucher    VoucherDTO
	Replayed   bool
	ServerTime time.Time
}

// UseCase orchestrates voucher claiming.
type UseCase struct {
	ClaimRepository repository.ClaimRepository
}

func formatWIB(t time.Time) string {
	wib := time.FixedZone("WIB", 7*3600)
	return t.In(wib).Format(time.RFC3339)
}

func buildClaimFingerprint(campaignID string) string {
	raw := "POST:/api/v1/campaigns/" + campaignID + "/claims"
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func validateInput(in Input) (string, string, error) {
	if in.Actor == nil || strings.TrimSpace(in.Actor.UserID) == "" {
		return "", "", domainerr.ErrUnauthenticated
	}
	if in.Actor.Role != enum.RoleCustomer {
		return "", "", domainerr.ErrForbidden
	}

	campaignID := strings.TrimSpace(in.CampaignID)
	if campaignID == "" || len(campaignID) > maxCampaignIDLen {
		return "", "", domainerr.ErrRequestInvalid
	}

	key := strings.TrimSpace(in.IdempotencyKey)
	if len(key) < minIdempotencyKeyLen || len(key) > maxIdempotencyKeyLen {
		return "", "", domainerr.ErrRequestInvalid
	}

	return campaignID, key, nil
}

// ClaimVoucher enforces auth/input rules and delegates atomic issuance to ClaimRepository.
func (u UseCase) ClaimVoucher(ctx context.Context, in Input) (Output, error) {
	campaignID, key, err := validateInput(in)
	if err != nil {
		return Output{}, err
	}

	res, err := u.ClaimRepository.ExecuteClaim(ctx, repository.ClaimParams{
		CampaignID:     campaignID,
		CustomerID:     in.Actor.UserID,
		IdempotencyKey: key,
		Fingerprint:    buildClaimFingerprint(campaignID),
		RequestID:      in.RequestID,
	})
	if err != nil {
		return Output{}, err
	}

	var redeemedAt *string
	if res.Voucher.RedeemedAt != nil {
		formatted := formatWIB(*res.Voucher.RedeemedAt)
		redeemedAt = &formatted
	}

	return Output{
		Voucher: VoucherDTO{
			ID:            res.Voucher.ID,
			CampaignID:    res.Voucher.CampaignID,
			CampaignTitle: res.Voucher.CampaignTitle,
			MerchantName:  res.Voucher.MerchantName,
			Status:        string(res.Voucher.State),
			ClaimedAt:     formatWIB(res.Voucher.ClaimedAt),
			ExpiresAt:     formatWIB(res.Voucher.ExpiresAt),
			RedeemedAt:    redeemedAt,
		},
		Replayed:   res.Replayed,
		ServerTime: res.ServerTime,
	}, nil
}
