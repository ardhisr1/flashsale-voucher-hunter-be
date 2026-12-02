package entity_test

import (
	"errors"
	"testing"
	"time"

	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
)

func sampleCampaign(pub enum.PublicationStatus, alloc, issued int, limit *int) entity.Campaign {
	base := time.Date(2026, 11, 25, 12, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	return entity.Campaign{
		ID:                    "C-1001",
		MerchantID:            "M-01",
		MerchantName:          "Pizza Palazzo",
		Category:              "FOOD_BEVERAGE",
		Title:                 "Lunch Rush - Pizza 50%",
		Allocation:            alloc,
		IssuedCount:           issued,
		StartsAt:              base,
		EndsAt:                base.Add(15 * time.Minute),
		ExpiresAt:             base.Add(11*time.Hour + 59*time.Minute),
		PublicationStatus:     pub,
		ClaimLimitPerCustomer: limit,
		Version:               1,
	}
}

func intPtrCampaign(v int) *int {
	return &v
}

func TestCampaignComputeState(t *testing.T) {
	base := time.Date(2026, 11, 25, 12, 0, 0, 0, time.FixedZone("WIB", 7*3600))

	tests := []struct {
		name     string
		campaign entity.Campaign
		now      time.Time
		expected enum.CampaignState
	}{
		{
			name:     "draft always returns DRAFT",
			campaign: sampleCampaign(enum.PublicationStatusDraft, 100, 0, intPtrCampaign(1)),
			now:      base.Add(5 * time.Minute),
			expected: enum.CampaignStateDraft,
		},
		{
			name:     "before startsAt returns UPCOMING",
			campaign: sampleCampaign(enum.PublicationStatusPublished, 100, 0, intPtrCampaign(1)),
			now:      base.Add(-1 * time.Second),
			expected: enum.CampaignStateUpcoming,
		},
		{
			name:     "at startsAt inclusive returns LIVE",
			campaign: sampleCampaign(enum.PublicationStatusPublished, 100, 10, intPtrCampaign(1)),
			now:      base,
			expected: enum.CampaignStateLive,
		},
		{
			name:     "at endsAt exclusive returns ENDED",
			campaign: sampleCampaign(enum.PublicationStatusPublished, 100, 10, intPtrCampaign(1)),
			now:      base.Add(15 * time.Minute),
			expected: enum.CampaignStateEnded,
		},
		{
			name:     "allocation exhausted during live window returns SOLD_OUT",
			campaign: sampleCampaign(enum.PublicationStatusPublished, 100, 100, intPtrCampaign(1)),
			now:      base.Add(5 * time.Minute),
			expected: enum.CampaignStateSoldOut,
		},
		{
			name:     "ended takes precedence when past endsAt even if sold out",
			campaign: sampleCampaign(enum.PublicationStatusPublished, 100, 100, intPtrCampaign(1)),
			now:      base.Add(20 * time.Minute),
			expected: enum.CampaignStateEnded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.campaign.ComputeState(tt.now)
			if got != tt.expected {
				t.Fatalf("expected %s, got %s", tt.expected, got)
			}
		})
	}
}

func TestCampaignValidateClaimable(t *testing.T) {
	base := time.Date(2026, 11, 25, 12, 0, 0, 0, time.FixedZone("WIB", 7*3600))

	tests := []struct {
		name               string
		campaign           entity.Campaign
		now                time.Time
		customerClaimCount int
		expectedErr        error
	}{
		{
			name:               "success - live campaign with remaining stock and under limit",
			campaign:           sampleCampaign(enum.PublicationStatusPublished, 100, 37, intPtrCampaign(1)),
			now:                base.Add(5 * time.Minute),
			customerClaimCount: 0,
			expectedErr:        nil,
		},
		{
			name:               "success - nil claim limit allows additional claim",
			campaign:           sampleCampaign(enum.PublicationStatusPublished, 100, 37, nil),
			now:                base.Add(5 * time.Minute),
			customerClaimCount: 3,
			expectedErr:        nil,
		},
		{
			name:               "error - draft campaign returns not found",
			campaign:           sampleCampaign(enum.PublicationStatusDraft, 100, 0, intPtrCampaign(1)),
			now:                base.Add(5 * time.Minute),
			customerClaimCount: 0,
			expectedErr:        domainerr.ErrResourceNotFound,
		},
		{
			name:               "error - upcoming campaign returns CAMPAIGN_NOT_LIVE",
			campaign:           sampleCampaign(enum.PublicationStatusPublished, 100, 0, intPtrCampaign(1)),
			now:                base.Add(-1 * time.Minute),
			customerClaimCount: 0,
			expectedErr:        domainerr.ErrCampaignNotLive,
		},
		{
			name:               "error - ended campaign returns CAMPAIGN_NOT_LIVE",
			campaign:           sampleCampaign(enum.PublicationStatusPublished, 100, 0, intPtrCampaign(1)),
			now:                base.Add(15 * time.Minute),
			customerClaimCount: 0,
			expectedErr:        domainerr.ErrCampaignNotLive,
		},
		{
			name:               "error - sold out returns SOLD_OUT",
			campaign:           sampleCampaign(enum.PublicationStatusPublished, 100, 100, intPtrCampaign(1)),
			now:                base.Add(5 * time.Minute),
			customerClaimCount: 0,
			expectedErr:        domainerr.ErrSoldOut,
		},
		{
			name:               "error - claim limit reached returns CLAIM_LIMIT_REACHED",
			campaign:           sampleCampaign(enum.PublicationStatusPublished, 100, 10, intPtrCampaign(1)),
			now:                base.Add(5 * time.Minute),
			customerClaimCount: 1,
			expectedErr:        domainerr.ErrClaimLimitReached,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.campaign.ValidateClaimable(tt.now, tt.customerClaimCount)
			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("expected %v, got %v", tt.expectedErr, err)
			}
		})
	}
}
