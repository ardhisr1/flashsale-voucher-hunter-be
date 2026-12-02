package vouchercode

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

const (
	// MinLength is the inclusive minimum voucher code length per the validation contract.
	MinLength = 8
	// MaxLength is the inclusive maximum voucher code length per the validation contract.
	MaxLength = 256
)

// ErrInvalidCode is returned when the raw code fails length validation.
var ErrInvalidCode = errors.New("invalid voucher code")

// Normalize applies the canonical normalization before hashing: TrimSpace + ToUpper.
func Normalize(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

// Validate checks the raw code length against the contract boundary (8-256 characters).
func Validate(raw string) error {
	if len(raw) < MinLength || len(raw) > MaxLength {
		return ErrInvalidCode
	}
	return nil
}

// Hash returns the hex-encoded HMAC-SHA256 of the normalized code.
// The digest must match the seeded code_hash values (char(64)).
func Hash(code, hmacKey string) string {
	mac := hmac.New(sha256.New, []byte(hmacKey))
	mac.Write([]byte(Normalize(code)))
	return hex.EncodeToString(mac.Sum(nil))
}

// HMACHasher is the production hasher backed by an HMAC key from configuration.
type HMACHasher struct {
	Key string
}

// Hash validates the raw code and returns its hex-encoded HMAC-SHA256 digest.
func (h HMACHasher) Hash(code string) (string, error) {
	if err := Validate(code); err != nil {
		return "", err
	}
	return Hash(code, h.Key), nil
}
