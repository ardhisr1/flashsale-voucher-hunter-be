package enum

// UserRole is the access role of a user, mirroring the users.role check constraint.
type UserRole string

const (
	UserRoleCustomer        UserRole = "CUSTOMER"
	UserRoleCashier         UserRole = "CASHIER"
	UserRoleMerchantManager UserRole = "MERCHANT_MANAGER"
	UserRoleOperator        UserRole = "OPERATOR"
)

// Valid reports whether the role is one of the known values.
func (r UserRole) Valid() bool {
	switch r {
	case UserRoleCustomer, UserRoleCashier, UserRoleMerchantManager, UserRoleOperator:
		return true
	default:
		return false
	}
}

// ParseUserRole converts a stored string into a UserRole.
func ParseUserRole(value string) (UserRole, bool) {
	role := UserRole(value)
	return role, role.Valid()
}

// IsMerchantStaff reports whether the role may operate merchant terminal flows
// (validation and redemption) per contract MR01.
func (r UserRole) IsMerchantStaff() bool {
	return r == UserRoleCashier || r == UserRoleMerchantManager
}
