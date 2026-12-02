package catalog_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"goproject/application/usecase/catalog"
	"goproject/domain/domainerr"
	"goproject/domain/entity"
	"goproject/domain/enum"
	"goproject/domain/repository"
	"goproject/domain/valueobject"
)

type stubCatalogRepo struct {
	listFn func(ctx context.Context, filter repository.CampaignFilter) (repository.CampaignListResult, error)
	findFn func(ctx context.Context, campaignID string) (entity.Campaign, time.Time, error)
}

func (s stubCatalogRepo) ListPublished(ctx context.Context, filter repository.CampaignFilter) (repository.CampaignListResult, error) {
	return s.listFn(ctx, filter)
}

func (s stubCatalogRepo) FindPublishedByID(ctx context.Context, campaignID string) (entity.Campaign, time.Time, error) {
	return s.findFn(ctx, campaignID)
}

func sampleCampaignEntity(pub enum.PublicationStatus) entity.Campaign {
	base := time.Date(2026, 11, 25, 12, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	val := 50
	limit := 1
	return entity.Campaign{
		ID:           "C-1001",
		MerchantID:   "M-01",
		MerchantName: "Pizza Palazzo",
		Category:     "FOOD_BEVERAGE",
		Title:        "Lunch Rush - Pizza 50%",
		Benefit: valueobject.Benefit{
			Kind:       enum.BenefitKindPercentage,
			Label:      "50% off",
			Value:      &val,
			Conditions: "Dine-in pizza orders only.",
		},
		MinTransactionIDR:      100000,
		Allocation:             100,
		IssuedCount:            37,
		StartsAt:               base,
		EndsAt:                 base.Add(15 * time.Minute),
		ExpiresAt:              base.Add(11*time.Hour + 59*time.Minute),
		PublicationStatus:      pub,
		ClaimLimitPerCustomer:  &limit,
		ParticipatingOutletIDs: []string{"O-0101"},
		Terms:                  []string{"Valid for dine-in pizza."},
		Version:                1,
	}
}

func TestListCampaigns(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 2, 12, 0, time.FixedZone("WIB", 7*3600))

	tests := []struct {
		name        string
		query       catalog.ListQuery
		repo        repository.CatalogRepository
		wantCount   int
		expectedErr error
		wantErr     bool
	}{
		{
			name:  "success - default limit returns campaigns",
			query: catalog.ListQuery{},
			repo: stubCatalogRepo{
				listFn: func(_ context.Context, f repository.CampaignFilter) (repository.CampaignListResult, error) {
					if f.Limit != 20 {
						t.Fatalf("expected default limit 20, got %d", f.Limit)
					}
					return repository.CampaignListResult{
						Items:      []entity.Campaign{sampleCampaignEntity(enum.PublicationStatusPublished)},
						ServerTime: now,
					}, nil
				},
			},
			wantCount: 1,
			wantErr:   false,
		},
		{
			name:        "error - limit exceeds max 100",
			query:       catalog.ListQuery{HasLimit: true, Limit: 101},
			repo:        stubCatalogRepo{},
			expectedErr: domainerr.ErrRequestInvalid,
			wantErr:     true,
		},
		{
			name:        "error - limit zero",
			query:       catalog.ListQuery{HasLimit: true, Limit: 0},
			repo:        stubCatalogRepo{},
			expectedErr: domainerr.ErrRequestInvalid,
			wantErr:     true,
		},
		{
			name:        "error - invalid availability",
			query:       catalog.ListQuery{Availability: "DRAFT"},
			repo:        stubCatalogRepo{},
			expectedErr: domainerr.ErrRequestInvalid,
			wantErr:     true,
		},
		{
			name:        "error - invalid sort",
			query:       catalog.ListQuery{Sort: "random"},
			repo:        stubCatalogRepo{},
			expectedErr: domainerr.ErrRequestInvalid,
			wantErr:     true,
		},
		{
			name:        "error - malformed cursor",
			query:       catalog.ListQuery{Cursor: "not-base64!"},
			repo:        stubCatalogRepo{},
			expectedErr: domainerr.ErrRequestInvalid,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := catalog.UseCase{CatalogRepository: tt.repo}
			res, err := uc.ListCampaigns(context.Background(), tt.query)
			if tt.wantErr {
				if !errors.Is(err, tt.expectedErr) {
					t.Fatalf("expected %v, got %v", tt.expectedErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(res.Items) != tt.wantCount {
				t.Fatalf("expected %d items, got %d", tt.wantCount, len(res.Items))
			}
			if res.Items[0].Remaining != 63 || res.Items[0].State != string(enum.CampaignStateLive) {
				t.Fatalf("unexpected computed fields: %+v", res.Items[0])
			}
		})
	}
}

func TestGetCampaign(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 2, 12, 0, time.FixedZone("WIB", 7*3600))

	tests := []struct {
		name        string
		campaignID  string
		repo        repository.CatalogRepository
		expectedErr error
		wantErr     bool
	}{
		{
			name:       "success - published campaign found",
			campaignID: "C-1001",
			repo: stubCatalogRepo{
				findFn: func(_ context.Context, id string) (entity.Campaign, time.Time, error) {
					return sampleCampaignEntity(enum.PublicationStatusPublished), now, nil
				},
			},
			wantErr: false,
		},
		{
			name:        "error - empty campaign ID",
			campaignID:  "   ",
			repo:        stubCatalogRepo{},
			expectedErr: domainerr.ErrRequestInvalid,
			wantErr:     true,
		},
		{
			name:       "error - draft campaign hidden as not found",
			campaignID: "C-9999",
			repo: stubCatalogRepo{
				findFn: func(_ context.Context, id string) (entity.Campaign, time.Time, error) {
					return sampleCampaignEntity(enum.PublicationStatusDraft), now, nil
				},
			},
			expectedErr: domainerr.ErrResourceNotFound,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := catalog.UseCase{CatalogRepository: tt.repo}
			got, serverTime, err := uc.GetCampaign(context.Background(), tt.campaignID)
			if tt.wantErr {
				if !errors.Is(err, tt.expectedErr) {
					t.Fatalf("expected %v, got %v", tt.expectedErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ID != tt.campaignID || serverTime.IsZero() {
				t.Fatalf("unexpected campaign response: %+v", got)
			}
		})
	}
}
