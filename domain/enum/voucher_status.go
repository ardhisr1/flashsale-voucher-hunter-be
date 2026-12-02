package enum

// VoucherStatus is the effective entitlement state exposed by the contract.
// EXPIRED is computed from the exclusive expiry and never persisted.
type VoucherStatus string

const (
	VoucherStatusActive   VoucherStatus = "ACTIVE"
	VoucherStatusRedeemed VoucherStatus = "REDEEMED"
	VoucherStatusExpired  VoucherStatus = "EXPIRED"
)

// Valid reports whether the status is one of the known values.
func (s VoucherStatus) Valid() bool {
	switch s {
	case VoucherStatusActive, VoucherStatusRedeemed, VoucherStatusExpired:
		return true
	default:
		return false
	}
}

// ParseVoucherStatus converts a request filter value into a VoucherStatus.
func ParseVoucherStatus(value string) (VoucherStatus, bool) {
	status := VoucherStatus(value)
	return status, status.Valid()
}
