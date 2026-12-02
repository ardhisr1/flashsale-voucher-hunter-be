package repository

import (
	"context"
	"time"

	"goproject/domain/entity"
	"goproject/domain/enum"
)

// CampaignFilter holds validated filter and pagination criteria for public campaign discovery.
type CampaignFilter struct {
	Limit           int
	CursorTimestamp *time.Time
	CursorID        string
	Query           string
	Category        string
	MerchantID      string
	Location        string
	Availability    enum.CampaignState
	Sort            enum.CampaignSort
}

// CampaignListResult represents a paginated list of published campaigns at a server snapshot.
type CampaignListResult struct {
	Items      []entity.Campaign
	NextCursor *string
	ServerTime time.Time
}

// CatalogRepository defines read operations for public campaign discovery.
type CatalogRepository interface {
	ListPublished(ctx context.Context, filter CampaignFilter) (CampaignListResult, error)
	FindPublishedByID(ctx context.Context, campaignID string) (entity.Campaign, time.Time, error)
}
