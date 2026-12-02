package idempotency_test

import (
	"testing"

	"goproject/pkg/idempotency"

	"github.com/stretchr/testify/assert"
)

func TestFingerprint(t *testing.T) {
	tests := []struct {
		name string
		a    []string
		b    []string
	}{
		{
			name: "equal - same parts same order",
			a:    []string{"REDEEM_VOUCHER", "/api/v1/merchant/vouchers/V-5001/redeem", "V-5001", "O-0101", "128000"},
			b:    []string{"REDEEM_VOUCHER", "/api/v1/merchant/vouchers/V-5001/redeem", "V-5001", "O-0101", "128000"},
		},
		{
			name: "different - different order",
			a:    []string{"REDEEM_VOUCHER", "V-5001"},
			b:    []string{"V-5001", "REDEEM_VOUCHER"},
		},
		{
			name: "different - different value",
			a:    []string{"bill", "128000"},
			b:    []string{"bill", "128001"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first := idempotency.Fingerprint(tt.a...)
			second := idempotency.Fingerprint(tt.b...)

			assert.Len(t, first, 64)
			if equalParts(tt.a, tt.b) {
				assert.Equal(t, first, second)
			} else {
				assert.NotEqual(t, first, second)
			}
		})
	}
}

func equalParts(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
