package enum

// VoucherState is the persisted entitlement state, mirroring the vouchers.state check constraint.
type VoucherState string

const (
	VoucherStateActive   VoucherState = "ACTIVE"
	VoucherStateRedeemed VoucherState = "REDEEMED"
)

// Valid reports whether the state is one of the known values.
func (s VoucherState) Valid() bool {
	return s == VoucherStateActive || s == VoucherStateRedeemed
}

// ParseVoucherState converts a stored string into a VoucherState.
func ParseVoucherState(value string) (VoucherState, bool) {
	state := VoucherState(value)
	return state, state.Valid()
}
