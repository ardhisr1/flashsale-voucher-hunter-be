package entity

// Outlet is a merchant branch that may honour campaign vouchers.
type Outlet struct {
	ID         string
	MerchantID string
	Name       string
}

// StaffMembership links a staff user to a merchant, optionally scoped to one outlet.
// A nil OutletID grants access to every outlet of the merchant (manager scope).
type StaffMembership struct {
	ID         string
	UserID     string
	MerchantID string
	OutletID   *string
}
