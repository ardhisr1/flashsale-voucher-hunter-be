package redemption

import (
	"context"
	"fmt"
	"strings"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/repository"
	"goproject/pkg/idempotency"
	"goproject/pkg/vouchercode"
)

const (
	minIdempotencyKeyLen   = 16
	maxIdempotencyKeyLen   = 128
	minVoucherIDLen        = 1
	maxVoucherIDLen        = 80
	minCodeLen             = 8
	maxCodeLen             = 256
	maxBillAmountIDR       = int64(1000000000000)
	redeemVoucherOperation = "REDEEM_VOUCHER"
)

// Input carries the boundary fields of a merchant validation request.
type ValidateInput struct {
	Actor     *entity.Actor
	Code      string
	OutletID  string
	RequestID string
}

// VoucherDTO represents the scoped voucher payload of a successful validation.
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

// ValidateOutput is the eligibility snapshot shown to the cashier (MV04).
type ValidateOutput struct {
	Eligible          bool
	Reason            string
	Voucher           *VoucherDTO
	MinTransactionIDR *int64
	ValidatedAt       time.Time
}

// RedeemInput carries the boundary fields of a merchant redemption request.
type RedeemInput struct {
	Actor          *entity.Actor
	VoucherID      string
	OutletID       string
	BillAmountIDR  int64
	IdempotencyKey string
	RequestID      string
}

// RedemptionDTO represents the redemption payload per api/merchant-redemtion.md.
type RedemptionDTO struct {
	ID            string `json:"id"`
	VoucherID     string `json:"voucherId"`
	OutletID      string `json:"outletId"`
	StaffID       string `json:"staffId"`
	BillAmountIDR int64  `json:"billAmountIdr"`
	RedeemedAt    string `json:"redeemedAt"`
}

// RedeemOutput is the committed redemption outcome and whether it was replayed.
type RedeemOutput struct {
	Redemption RedemptionDTO
	Replayed   bool
	ServerTime time.Time
}

// UseCase orchestrates merchant validation and redemption.
// Outlet scope enforcement happens inside the repository transaction (MV02).
type UseCase struct {
	RedemptionRepository repository.VoucherRedemptionRepository
	Hasher               *vouchercode.Hasher
}

func formatWIB(t time.Time) string {
	wib := time.FixedZone("WIB", 7*3600)
	return t.In(wib).Format(time.RFC3339)
}

func requireStaffActor(actor *entity.Actor) error {
	if actor == nil || strings.TrimSpace(actor.UserID) == "" {
		return domainerr.ErrUnauthenticated
	}
	if !actor.Role.IsMerchantStaff() {
		return domainerr.ErrForbidden
	}
	return nil
}

func buildRedeemFingerprint(voucherID, outletID string, billAmountIDR int64) string {
	canonicalBody := fmt.Sprintf(`{"billAmountIdr":%d,"outletId":%q}`, billAmountIDR, outletID)
	return idempotency.BuildFingerprint("POST", "/api/v1/merchant/vouchers/"+voucherID+"/redeem", []byte(canonicalBody))
}

// ValidateVoucher enforces staff/origin rules and returns the scoped eligibility snapshot.
func (u UseCase) ValidateVoucher(ctx context.Context, in ValidateInput) (ValidateOutput, error) {
	if err := requireStaffActor(in.Actor); err != nil {
		return ValidateOutput{}, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) < minCodeLen || len(code) > maxCodeLen {
		return ValidateOutput{}, domainerr.ErrRequestInvalid
	}
	outletID := strings.TrimSpace(in.OutletID)
	if outletID == "" {
		return ValidateOutput{}, domainerr.ErrRequestInvalid
	}
	if u.Hasher == nil {
		return ValidateOutput{}, fmt.Errorf("%w: voucher hasher not configured", domainerr.ErrInternal)
	}

	res, err := u.RedemptionRepository.ExecuteValidation(ctx, repository.ValidationParams{
		CodeHash:  u.Hasher.Hash(code),
		OutletID:  outletID,
		StaffID:   in.Actor.UserID,
		RequestID: in.RequestID,
	})
	if err != nil {
		return ValidateOutput{}, err
	}

	return ValidateOutput{
		Eligible:          res.Eligible,
		Reason:            res.Reason,
		Voucher:           mapVoucherDTO(res.Voucher, res.ValidatedAt),
		MinTransactionIDR: res.MinTransactionIDR,
		ValidatedAt:       res.ValidatedAt,
	}, nil
}

// RedeemVoucher enforces staff/idempotency rules and delegates the atomic
// redemption transaction to VoucherRedemptionRepository.
func (u UseCase) RedeemVoucher(ctx context.Context, in RedeemInput) (RedeemOutput, error) {
	if err := requireStaffActor(in.Actor); err != nil {
		return RedeemOutput{}, err
	}

	voucherID := strings.TrimSpace(in.VoucherID)
	if len(voucherID) < minVoucherIDLen || len(voucherID) > maxVoucherIDLen {
		return RedeemOutput{}, domainerr.ErrRequestInvalid
	}
	outletID := strings.TrimSpace(in.OutletID)
	if outletID == "" {
		return RedeemOutput{}, domainerr.ErrRequestInvalid
	}
	key := strings.TrimSpace(in.IdempotencyKey)
	if len(key) < minIdempotencyKeyLen || len(key) > maxIdempotencyKeyLen {
		return RedeemOutput{}, domainerr.ErrRequestInvalid
	}
	if in.BillAmountIDR < 0 || in.BillAmountIDR > maxBillAmountIDR {
		return RedeemOutput{}, domainerr.ErrRequestInvalid
	}

	res, err := u.RedemptionRepository.ExecuteRedemption(ctx, repository.RedeemParams{
		VoucherID:      voucherID,
		OutletID:       outletID,
		StaffID:        in.Actor.UserID,
		BillAmountIDR:  in.BillAmountIDR,
		IdempotencyKey: key,
		Fingerprint:    buildRedeemFingerprint(voucherID, outletID, in.BillAmountIDR),
		RequestID:      in.RequestID,
	})
	if err != nil {
		return RedeemOutput{}, err
	}

	return RedeemOutput{
		Redemption: RedemptionDTO{
			ID:            res.Redemption.ID,
			VoucherID:     res.Redemption.VoucherID,
			OutletID:      res.Redemption.OutletID,
			StaffID:       res.Redemption.StaffID,
			BillAmountIDR: res.Redemption.BillAmountIDR,
			RedeemedAt:    formatWIB(res.Redemption.RedeemedAt),
		},
		Replayed:   res.Replayed,
		ServerTime: res.ServerTime,
	}, nil
}

func mapVoucherDTO(v *entity.Voucher, now time.Time) *VoucherDTO {
	if v == nil {
		return nil
	}
	var redeemedAt *string
	if v.RedeemedAt != nil {
		formatted := formatWIB(*v.RedeemedAt)
		redeemedAt = &formatted
	}
	return &VoucherDTO{
		ID:            v.ID,
		CampaignID:    v.CampaignID,
		CampaignTitle: v.CampaignTitle,
		MerchantName:  v.MerchantName,
		Status:        string(v.EffectiveStatus(now)),
		ClaimedAt:     formatWIB(v.ClaimedAt),
		ExpiresAt:     formatWIB(v.ExpiresAt),
		RedeemedAt:    redeemedAt,
	}
}
