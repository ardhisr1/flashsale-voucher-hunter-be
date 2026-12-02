package enum

// CampaignState represents the computed lifecycle state of a campaign.
type CampaignState string

const (
	CampaignStateDraft    CampaignState = "DRAFT"
	CampaignStateUpcoming CampaignState = "UPCOMING"
	CampaignStateLive     CampaignState = "LIVE"
	CampaignStateSoldOut  CampaignState = "SOLD_OUT"
	CampaignStateEnded    CampaignState = "ENDED"
)

// IsValidAvailabilityFilter reports whether the value is an allowed public availability filter.
func (s CampaignState) IsValidAvailabilityFilter() bool {
	switch s {
	case CampaignStateUpcoming, CampaignStateLive, CampaignStateSoldOut, CampaignStateEnded:
		return true
	default:
		return false
	}
}
