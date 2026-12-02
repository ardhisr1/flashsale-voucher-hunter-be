package enum

// IsMerchantStaff reports whether the role may operate merchant terminal flows
// (validation and redemption) per contract MR01.
func (r Role) IsMerchantStaff() bool {
	return r == RoleCashier || r == RoleMerchantManager
}
