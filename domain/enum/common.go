package enum

// PublicationStatus represents whether a campaign is visible to the public catalog.
type PublicationStatus string

const (
	PublicationStatusDraft     PublicationStatus = "DRAFT"
	PublicationStatusPublished PublicationStatus = "PUBLISHED"
)

// Role represents an authenticated user's role.
type Role string

const (
	RoleCustomer        Role = "CUSTOMER"
	RoleCashier         Role = "CASHIER"
	RoleMerchantManager Role = "MERCHANT_MANAGER"
	RoleOperator        Role = "OPERATOR"
)

// VoucherState represents the persisted entitlement state of a voucher.
type VoucherState string

const (
	VoucherStateActive   VoucherState = "ACTIVE"
	VoucherStateRedeemed VoucherState = "REDEEMED"
)

// CampaignSort represents supported campaign catalog sorting modes.
type CampaignSort string

const (
	CampaignSortEndingSoon   CampaignSort = "endingSoon"
	CampaignSortStartingSoon CampaignSort = "startingSoon"
	CampaignSortNewest       CampaignSort = "newest"
)

// IsValid reports whether the sort option is supported.
func (s CampaignSort) IsValid() bool {
	switch s {
	case CampaignSortEndingSoon, CampaignSortStartingSoon, CampaignSortNewest:
		return true
	default:
		return false
	}
}
