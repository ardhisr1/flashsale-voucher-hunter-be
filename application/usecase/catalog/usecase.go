package catalog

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
	defaultLimit  = 20
	maxLimit      = 100
	maxCampaignID = 80
)

// ListQuery represents raw filter and pagination inputs from the HTTP layer.
type ListQuery struct {
	HasLimit     bool
	Limit        int
	Cursor       string
	Query        string
	Category     string
	MerchantID   string
	Location     string
	Availability string
	Sort         string
}

// BenefitDTO represents the JSON benefit structure.
type BenefitDTO struct {
	Kind       string `json:"kind"`
	Label      string `json:"label"`
	Value      *int   `json:"value"`
	Conditions string `json:"conditions"`
}

// CampaignDTO represents the public campaign JSON model in api/campaigns.md and api/campaign-detail.md.
type CampaignDTO struct {
	ID                     string     `json:"id"`
	MerchantID             string     `json:"merchantId"`
	MerchantName           string     `json:"merchantName"`
	Category               string     `json:"category"`
	Title                  string     `json:"title"`
	Benefit                BenefitDTO `json:"benefit"`
	MinTransactionIDR      int64      `json:"minTransactionIdr"`
	Allocation             int        `json:"allocation"`
	IssuedCount            int        `json:"issuedCount"`
	Remaining              int        `json:"remaining"`
	StartsAt               string     `json:"startsAt"`
	EndsAt                 string     `json:"endsAt"`
	ExpiresAt              string     `json:"expiresAt"`
	State                  string     `json:"state"`
	ClaimLimitPerCustomer  *int       `json:"claimLimitPerCustomer"`
	ParticipatingOutletIDs []string   `json:"participatingOutletIds"`
	Terms                  []string   `json:"terms"`
	Version                int        `json:"version"`
}

// ListResult holds the paginated campaigns and snapshot server time.
type ListResult struct {
	Items      []CampaignDTO `json:"items"`
	NextCursor *string       `json:"nextCursor"`
	ServerTime time.Time     `json:"-"`
}

// UseCase orchestrates public campaign discovery operations.
type UseCase struct {
	CatalogRepository repository.CatalogRepository
}

func formatWIB(t time.Time) string {
	wib := time.FixedZone("WIB", 7*3600)
	return t.In(wib).Format(time.RFC3339)
}

func mapCampaignDTO(c entity.Campaign, now time.Time) CampaignDTO {
	outlets := c.ParticipatingOutletIDs
	if outlets == nil {
		outlets = []string{}
	}
	terms := c.Terms
	if terms == nil {
		terms = []string{}
	}
	return CampaignDTO{
		ID:           c.ID,
		MerchantID:   c.MerchantID,
		MerchantName: c.MerchantName,
		Category:     c.Category,
		Title:        c.Title,
		Benefit: BenefitDTO{
			Kind:       string(c.Benefit.Kind),
			Label:      c.Benefit.Label,
			Value:      c.Benefit.Value,
			Conditions: c.Benefit.Conditions,
		},
		MinTransactionIDR:      c.MinTransactionIDR,
		Allocation:             c.Allocation,
		IssuedCount:            c.IssuedCount,
		Remaining:              c.Remaining(),
		StartsAt:               formatWIB(c.StartsAt),
		EndsAt:                 formatWIB(c.EndsAt),
		ExpiresAt:              formatWIB(c.ExpiresAt),
		State:                  string(c.ComputeState(now)),
		ClaimLimitPerCustomer:  c.ClaimLimitPerCustomer,
		ParticipatingOutletIDs: outlets,
		Terms:                  terms,
		Version:                c.Version,
	}
}

func buildFilter(q ListQuery) (repository.CampaignFilter, error) {
	limit := defaultLimit
	if q.HasLimit {
		if q.Limit < 1 || q.Limit > maxLimit {
			return repository.CampaignFilter{}, domainerr.ErrRequestInvalid
		}
		limit = q.Limit
	}

	var avail enum.CampaignState
	if q.Availability != "" {
		avail = enum.CampaignState(strings.TrimSpace(q.Availability))
		if !avail.IsValidAvailabilityFilter() {
			return repository.CampaignFilter{}, domainerr.ErrRequestInvalid
		}
	}

	var sortMode enum.CampaignSort
	if q.Sort != "" {
		sortMode = enum.CampaignSort(strings.TrimSpace(q.Sort))
		if !sortMode.IsValid() {
			return repository.CampaignFilter{}, domainerr.ErrRequestInvalid
		}
	}

	var cursorTS *time.Time
	var cursorID string
	if strings.TrimSpace(q.Cursor) != "" {
		c, err := pagination.DecodeCursor(q.Cursor)
		if err != nil {
			return repository.CampaignFilter{}, domainerr.ErrRequestInvalid
		}
		cursorTS = &c.Timestamp
		cursorID = c.ID
	}

	return repository.CampaignFilter{
		Limit:           limit,
		CursorTimestamp: cursorTS,
		CursorID:        cursorID,
		Query:           strings.TrimSpace(q.Query),
		Category:        strings.TrimSpace(q.Category),
		MerchantID:      strings.TrimSpace(q.MerchantID),
		Location:        strings.TrimSpace(q.Location),
		Availability:    avail,
		Sort:            sortMode,
	}, nil
}

// ListCampaigns validates filter parameters and returns published campaigns.
func (u UseCase) ListCampaigns(ctx context.Context, q ListQuery) (ListResult, error) {
	filter, err := buildFilter(q)
	if err != nil {
		return ListResult{}, err
	}

	res, err := u.CatalogRepository.ListPublished(ctx, filter)
	if err != nil {
		return ListResult{}, err
	}

	items := make([]CampaignDTO, 0, len(res.Items))
	for _, c := range res.Items {
		items = append(items, mapCampaignDTO(c, res.ServerTime))
	}

	return ListResult{
		Items:      items,
		NextCursor: res.NextCursor,
		ServerTime: res.ServerTime,
	}, nil
}

// GetCampaign validates the campaign identifier and returns a published campaign detail.
func (u UseCase) GetCampaign(ctx context.Context, campaignID string) (CampaignDTO, time.Time, error) {
	cleanID := strings.TrimSpace(campaignID)
	if cleanID == "" || len(cleanID) > maxCampaignID {
		return CampaignDTO{}, time.Time{}, domainerr.ErrRequestInvalid
	}

	c, now, err := u.CatalogRepository.FindPublishedByID(ctx, cleanID)
	if err != nil {
		return CampaignDTO{}, time.Time{}, err
	}
	if c.PublicationStatus != enum.PublicationStatusPublished {
		return CampaignDTO{}, time.Time{}, domainerr.ErrResourceNotFound
	}

	return mapCampaignDTO(c, now), now, nil
}
