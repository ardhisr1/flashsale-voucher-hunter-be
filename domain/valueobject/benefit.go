package valueobject

import (
	"errors"
	"strings"

	"goproject/domain/enum"
)

var (
	errInvalidBenefitKind  = errors.New("invalid benefit kind")
	errEmptyBenefitLabel   = errors.New("benefit label is required")
	errInvalidBenefitValue = errors.New("invalid benefit value for kind")
)

// Benefit is an immutable value object describing a campaign's promotional value.
type Benefit struct {
	Kind       enum.BenefitKind
	Label      string
	Value      *int
	Conditions string
}

func validateBenefitValue(kind enum.BenefitKind, value *int) error {
	switch kind {
	case enum.BenefitKindPercentage:
		if value == nil || *value <= 0 || *value > 100 {
			return errInvalidBenefitValue
		}
	case enum.BenefitKindFixedAmount:
		if value == nil || *value <= 0 {
			return errInvalidBenefitValue
		}
	case enum.BenefitKindBuyOneGetOne:
		if value != nil {
			return errInvalidBenefitValue
		}
	}
	return nil
}

// NewBenefit validates and constructs a Benefit value object.
func NewBenefit(kind enum.BenefitKind, label string, value *int, conditions string) (Benefit, error) {
	if !kind.IsValid() {
		return Benefit{}, errInvalidBenefitKind
	}
	if strings.TrimSpace(label) == "" {
		return Benefit{}, errEmptyBenefitLabel
	}
	if err := validateBenefitValue(kind, value); err != nil {
		return Benefit{}, err
	}
	var copiedVal *int
	if value != nil {
		v := *value
		copiedVal = &v
	}
	return Benefit{
		Kind:       kind,
		Label:      label,
		Value:      copiedVal,
		Conditions: conditions,
	}, nil
}
