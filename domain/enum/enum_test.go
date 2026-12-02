package enum_test

import (
	"testing"

	"goproject/domain/enum"

	"github.com/stretchr/testify/assert"
)

func TestUserRole(t *testing.T) {
	tests := []struct {
		name          string
		role          enum.UserRole
		expectedValid bool
		expectedStaff bool
	}{
		{
			name:          "customer is valid and not merchant staff",
			role:          enum.UserRoleCustomer,
			expectedValid: true,
			expectedStaff: false,
		},
		{
			name:          "cashier is valid merchant staff",
			role:          enum.UserRoleCashier,
			expectedValid: true,
			expectedStaff: true,
		},
		{
			name:          "merchant manager is valid merchant staff",
			role:          enum.UserRoleMerchantManager,
			expectedValid: true,
			expectedStaff: true,
		},
		{
			name:          "operator is valid and not merchant staff",
			role:          enum.UserRoleOperator,
			expectedValid: true,
			expectedStaff: false,
		},
		{
			name:          "unknown role is invalid",
			role:          enum.UserRole("SUPERUSER"),
			expectedValid: false,
			expectedStaff: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedValid, tt.role.Valid())
			assert.Equal(t, tt.expectedStaff, tt.role.IsMerchantStaff())

			parsed, ok := enum.ParseUserRole(string(tt.role))
			if tt.expectedValid {
				assert.True(t, ok)
				assert.Equal(t, tt.role, parsed)
			} else {
				assert.False(t, ok)
			}
		})
	}
}

func TestVoucherState(t *testing.T) {
	tests := []struct {
		name          string
		state         enum.VoucherState
		expectedValid bool
	}{
		{name: "active is valid", state: enum.VoucherStateActive, expectedValid: true},
		{name: "redeemed is valid", state: enum.VoucherStateRedeemed, expectedValid: true},
		{name: "unknown is invalid", state: enum.VoucherState("EXPIRED"), expectedValid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedValid, tt.state.Valid())

			parsed, ok := enum.ParseVoucherState(string(tt.state))
			assert.Equal(t, tt.expectedValid, ok)
			if tt.expectedValid {
				assert.Equal(t, tt.state, parsed)
			}
		})
	}
}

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

func TestActivityOperation(t *testing.T) {
	tests := []struct {
		name          string
		operation     enum.ActivityOperation
		expectedValid bool
	}{
		{name: "validation is valid", operation: enum.ActivityOperationValidation, expectedValid: true},
		{name: "redemption is valid", operation: enum.ActivityOperationRedemption, expectedValid: true},
		{name: "unknown is invalid", operation: enum.ActivityOperation("CLAIM"), expectedValid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedValid, tt.operation.Valid())
		})
	}
}

func TestIdempotencyStatus(t *testing.T) {
	tests := []struct {
		name          string
		status        enum.IdempotencyStatus
		expectedValid bool
	}{
		{name: "in progress is valid", status: enum.IdempotencyStatusInProgress, expectedValid: true},
		{name: "completed is valid", status: enum.IdempotencyStatusCompleted, expectedValid: true},
		{name: "unknown is invalid", status: enum.IdempotencyStatus("FAILED"), expectedValid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedValid, tt.status.Valid())
		})
	}
}
