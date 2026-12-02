package valueobject_test

import (
	"testing"

	"goproject/domain/enum"
	"goproject/domain/valueobject"
)

func intPtr(v int) *int {
	return &v
}

func TestNewBenefit(t *testing.T) {
	tests := []struct {
		name       string
		kind       enum.BenefitKind
		label      string
		value      *int
		conditions string
		wantErr    bool
	}{
		{
			name:       "success - percentage benefit",
			kind:       enum.BenefitKindPercentage,
			label:      "50% off",
			value:      intPtr(50),
			conditions: "Dine-in pizza orders only.",
			wantErr:    false,
		},
		{
			name:       "success - fixed amount benefit",
			kind:       enum.BenefitKindFixedAmount,
			label:      "IDR 150K off",
			value:      intPtr(150000),
			conditions: "Footwear items only.",
			wantErr:    false,
		},
		{
			name:       "success - buy one get one with nil value",
			kind:       enum.BenefitKindBuyOneGetOne,
			label:      "Buy 1 Get 1",
			value:      nil,
			conditions: "Any handcrafted latte.",
			wantErr:    false,
		},
		{
			name:       "error - unsupported benefit kind",
			kind:       enum.BenefitKind("FREE_SHIPPING"),
			label:      "Free",
			value:      nil,
			conditions: "Any order.",
			wantErr:    true,
		},
		{
			name:       "error - percentage out of range",
			kind:       enum.BenefitKindPercentage,
			label:      "150% off",
			value:      intPtr(150),
			conditions: "Invalid.",
			wantErr:    true,
		},
		{
			name:       "error - buy one get one must not have value",
			kind:       enum.BenefitKindBuyOneGetOne,
			label:      "Buy 1 Get 1",
			value:      intPtr(1),
			conditions: "Invalid.",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := valueobject.NewBenefit(tt.kind, tt.label, tt.value, tt.conditions)
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr=%v, got err=%v", tt.wantErr, err)
			}
			if tt.wantErr {
				return
			}
			if got.Kind != tt.kind || got.Label != tt.label {
				t.Fatalf("unexpected benefit fields: %+v", got)
			}
		})
	}
}
