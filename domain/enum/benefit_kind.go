package enum

// BenefitKind represents the discount calculation family of a campaign benefit.
type BenefitKind string

const (
	BenefitKindPercentage   BenefitKind = "PERCENTAGE"
	BenefitKindFixedAmount  BenefitKind = "FIXED_AMOUNT"
	BenefitKindBuyOneGetOne BenefitKind = "BUY_ONE_GET_ONE"
)

// IsValid reports whether the BenefitKind is a supported enum value.
func (k BenefitKind) IsValid() bool {
	switch k {
	case BenefitKindPercentage, BenefitKindFixedAmount, BenefitKindBuyOneGetOne:
		return true
	default:
		return false
	}
}
