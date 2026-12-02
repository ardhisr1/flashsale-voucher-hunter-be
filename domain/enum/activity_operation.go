package enum

// ActivityOperation is the merchant-side operation recorded in the activities table.
type ActivityOperation string

const (
	ActivityOperationValidation ActivityOperation = "VALIDATION"
	ActivityOperationRedemption ActivityOperation = "REDEMPTION"
)

// Valid reports whether the operation is one of the known values.
func (o ActivityOperation) Valid() bool {
	return o == ActivityOperationValidation || o == ActivityOperationRedemption
}
