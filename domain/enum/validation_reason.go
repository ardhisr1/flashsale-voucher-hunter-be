package enum

// ValidationReason is the domain outcome reason of a merchant validation, per contract MV05/MV06.
type ValidationReason string

const (
	ValidationReasonValid           ValidationReason = "VALID"
	ValidationReasonInvalidCode     ValidationReason = "INVALID_CODE"
	ValidationReasonExpired         ValidationReason = "EXPIRED"
	ValidationReasonAlreadyRedeemed ValidationReason = "ALREADY_REDEEMED"
	ValidationReasonNotHonoured     ValidationReason = "NOT_HONOURED"
)

// Valid reports whether the reason is one of the known values.
func (r ValidationReason) Valid() bool {
	switch r {
	case ValidationReasonValid, ValidationReasonInvalidCode, ValidationReasonExpired,
		ValidationReasonAlreadyRedeemed, ValidationReasonNotHonoured:
		return true
	default:
		return false
	}
}

// Eligible reports whether the reason allows the cashier to continue to bill entry.
func (r ValidationReason) Eligible() bool {
	return r == ValidationReasonValid
}
