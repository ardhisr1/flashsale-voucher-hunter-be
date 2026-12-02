package entity

import (
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/enum"
	"goproject/domain/valueobject"
)

// Campaign represents a flash-sale voucher promotion aggregate.
type Campaign struct {
	ID                     string
	MerchantID             string
	MerchantName           string
	Category               string
	Title                  string
	Benefit                valueobject.Benefit
	MinTransactionIDR      int64
	Allocation             int
	IssuedCount            int
	StartsAt               time.Time
	EndsAt                 time.Time
	ExpiresAt              time.Time
	PublicationStatus      enum.PublicationStatus
	ClaimLimitPerCustomer  *int
	ParticipatingOutletIDs []string
	Terms                  []string
	Version                int
}

// Remaining returns the unissued voucher quota.
func (c Campaign) Remaining() int {
	rem := c.Allocation - c.IssuedCount
	if rem < 0 {
		return 0
	}
	return rem
}

// ComputeState evaluates the snapshot campaign state against the authoritative database time.
func (c Campaign) ComputeState(now time.Time) enum.CampaignState {
	if c.PublicationStatus != enum.PublicationStatusPublished {
		return enum.CampaignStateDraft
	}
	if now.Before(c.StartsAt) {
		return enum.CampaignStateUpcoming
	}
	if !now.Before(c.EndsAt) {
		return enum.CampaignStateEnded
	}
	if c.IssuedCount >= c.Allocation {
		return enum.CampaignStateSoldOut
	}
	return enum.CampaignStateLive
}

// ValidateClaimable checks all campaign invariants required before issuing a voucher.
func (c Campaign) ValidateClaimable(now time.Time, customerClaimCount int) error {
	if c.PublicationStatus != enum.PublicationStatusPublished {
		return domainerr.ErrResourceNotFound
	}
	if now.Before(c.StartsAt) || !now.Before(c.EndsAt) || !now.Before(c.ExpiresAt) {
		return domainerr.ErrCampaignNotLive
	}
	if c.IssuedCount >= c.Allocation {
		return domainerr.ErrSoldOut
	}
	if c.ClaimLimitPerCustomer != nil && customerClaimCount >= *c.ClaimLimitPerCustomer {
		return domainerr.ErrClaimLimitReached
	}
	return nil
}
