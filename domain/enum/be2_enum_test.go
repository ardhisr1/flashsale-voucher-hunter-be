package enum_test

import (
	"testing"

	"goproject/domain/enum"

	"github.com/stretchr/testify/assert"
)

func TestVoucherStatus(t *testing.T) {
	tests := []struct {
		name          string
		status        enum.VoucherStatus
		expectedValid bool
	}{
		{name: "active is valid", status: enum.VoucherStatusActive, expectedValid: true},
		{name: "redeemed is valid", status: enum.VoucherStatusRedeemed, expectedValid: true},
		{name: "expired is valid", status: enum.VoucherStatusExpired, expectedValid: true},
		{name: "unknown is invalid", status: enum.VoucherStatus("PENDING"), expectedValid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedValid, tt.status.Valid())

			parsed, ok := enum.ParseVoucherStatus(string(tt.status))
			assert.Equal(t, tt.expectedValid, ok)
			if tt.expectedValid {
				assert.Equal(t, tt.status, parsed)
			}
		})
	}
}

func TestValidationReason(t *testing.T) {
	tests := []struct {
		name             string
		reason           enum.ValidationReason
		expectedValid    bool
		expectedEligible bool
	}{
		{name: "valid is eligible", reason: enum.ValidationReasonValid, expectedValid: true, expectedEligible: true},
		{name: "invalid code is not eligible", reason: enum.ValidationReasonInvalidCode, expectedValid: true, expectedEligible: false},
		{name: "expired is not eligible", reason: enum.ValidationReasonExpired, expectedValid: true, expectedEligible: false},
		{name: "already redeemed is not eligible", reason: enum.ValidationReasonAlreadyRedeemed, expectedValid: true, expectedEligible: false},
		{name: "not honoured is not eligible", reason: enum.ValidationReasonNotHonoured, expectedValid: true, expectedEligible: false},
		{name: "unknown is invalid", reason: enum.ValidationReason("RESERVED"), expectedValid: false, expectedEligible: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedValid, tt.reason.Valid())
			assert.Equal(t, tt.expectedEligible, tt.reason.Eligible())
		})
	}
}
