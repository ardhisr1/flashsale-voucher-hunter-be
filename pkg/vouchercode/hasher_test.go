package vouchercode_test

import (
	"testing"

	"goproject/pkg/vouchercode"
)

func TestNormalizeAndHash(t *testing.T) {
	hasher, err := vouchercode.NewHasher([]byte("dev-flash-voucher-hmac-key"))
	if err != nil {
		t.Fatalf("unexpected hasher error: %v", err)
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "success - already normalized",
			input:    "PZ-LR50-8F3K-2Q9X",
			expected: hasher.Hash("PZ-LR50-8F3K-2Q9X"),
		},
		{
			name:     "success - lowercase and surrounding spaces match normalized hash",
			input:    "  pz-lr50-8f3k-2q9x \t",
			expected: hasher.Hash("PZ-LR50-8F3K-2Q9X"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hasher.Hash(tt.input)
			if len(got) != 64 {
				t.Fatalf("expected 64-char hex hash, got %d (%s)", len(got), got)
			}
			if got != tt.expected {
				t.Fatalf("expected %s, got %s", tt.expected, got)
			}
		})
	}
}

func TestNewHasherValidation(t *testing.T) {
	tests := []struct {
		name    string
		secret  []byte
		wantErr bool
	}{
		{
			name:    "error - empty secret",
			secret:  nil,
			wantErr: true,
		},
		{
			name:    "success - valid secret",
			secret:  []byte("dev-flash-voucher-hmac-key"),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := vouchercode.NewHasher(tt.secret)
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr=%v, got err=%v", tt.wantErr, err)
			}
		})
	}
}

func TestGenerateAndEncrypt(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")

	cipher, err := vouchercode.NewCipher(key)
	if err != nil {
		t.Fatalf("unexpected cipher error: %v", err)
	}

	code, err := vouchercode.GenerateCode("FVH")
	if err != nil {
		t.Fatalf("unexpected generate error: %v", err)
	}
	if len(code) != 18 {
		t.Fatalf("expected length 18 (FVH-XXXX-XXXX-XXXX), got %d (%s)", len(code), code)
	}

	encrypted, err := cipher.Encrypt(code)
	if err != nil {
		t.Fatalf("unexpected encrypt error: %v", err)
	}
	if len(encrypted) == 0 {
		t.Fatal("expected non-empty encrypted bytes")
	}

	decrypted, err := cipher.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("unexpected decrypt error: %v", err)
	}
	if decrypted != code {
		t.Fatalf("expected %s, got %s", code, decrypted)
	}
}
