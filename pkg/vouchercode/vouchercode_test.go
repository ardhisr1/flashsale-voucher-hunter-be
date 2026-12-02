package vouchercode_test

import (
	"strings"
	"testing"

	"goproject/pkg/vouchercode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// devHMACKey must match the seeded migration key (see .env.example).
const devHMACKey = "dev-flash-voucher-hmac-key"

// expectedDigest is the HMAC-SHA256 hex of the normalized seeded code "PZ-LR50-8F3K-2Q9X".
const expectedDigest = "0ea2ef57580c00ea235ed45141e03e9ca38a41448401246bdef6467e8f766c8c"

func TestNormalize(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		expected string
	}{
		{
			name:     "success - trims space and uppercases",
			raw:      "  pz-lr50-8f3k-2q9x  ",
			expected: "PZ-LR50-8F3K-2Q9X",
		},
		{
			name:     "success - already normalized",
			raw:      "PZ-LR50-8F3K-2Q9X",
			expected: "PZ-LR50-8F3K-2Q9X",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, vouchercode.Normalize(tt.raw))
		})
	}
}

func TestHash(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		key      string
		expected string
	}{
		{
			name:     "success - seeded code digest matches database seed",
			code:     " pz-lr50-8f3k-2q9x ",
			key:      devHMACKey,
			expected: expectedDigest,
		},
		{
			name:     "success - different key yields different digest",
			code:     "PZ-LR50-8F3K-2Q9X",
			key:      "another-key",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			digest := vouchercode.Hash(tt.code, tt.key)
			assert.Len(t, digest, 64)
			if tt.expected != "" {
				assert.Equal(t, tt.expected, digest)
			} else {
				assert.NotEqual(t, expectedDigest, digest)
			}
		})
	}
}

func TestHMACHasherHash(t *testing.T) {
	hasher := vouchercode.HMACHasher{Key: devHMACKey}

	tests := []struct {
		name    string
		code    string
		wantErr bool
	}{
		{
			name:    "success - valid code",
			code:    "PZ-LR50-8F3K-2Q9X",
			wantErr: false,
		},
		{
			name:    "success - minimum boundary length",
			code:    strings.Repeat("A", vouchercode.MinLength),
			wantErr: false,
		},
		{
			name:    "success - maximum boundary length",
			code:    strings.Repeat("A", vouchercode.MaxLength),
			wantErr: false,
		},
		{
			name:    "error - below minimum length",
			code:    "SHORT-1",
			wantErr: true,
		},
		{
			name:    "error - empty code",
			code:    "",
			wantErr: true,
		},
		{
			name:    "error - above maximum length",
			code:    strings.Repeat("A", vouchercode.MaxLength+1),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			digest, err := hasher.Hash(tt.code)
			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, vouchercode.ErrInvalidCode)
				assert.Empty(t, digest)
				return
			}
			require.NoError(t, err)
			assert.Len(t, digest, 64)
		})
	}
}
