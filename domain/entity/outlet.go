package entity

// Outlet is a merchant branch that may honour campaign vouchers.
type Outlet struct {
	ID           string
	MerchantID   string
	MerchantName string
	Name         string
}
