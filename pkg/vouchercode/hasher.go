package vouchercode

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math/big"
	"strings"
)

const (
	// DefaultDevHMACKey matches the seeded migration hash key for local dev.
	DefaultDevHMACKey = "dev-flash-voucher-hmac-key"
	codeAlphabet      = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
	segmentCount      = 3
	segmentLength     = 4
	aes256KeyBytes    = 32
)

var (
	errEmptyHMACKey   = errors.New("hmac secret key must not be empty")
	errInvalidAESKey  = errors.New("aes-256-gcm key must be 32 bytes")
	errEmptyPrefix    = errors.New("voucher code prefix must not be empty")
	errInvalidPayload = errors.New("encrypted payload too short")
)

// Hasher normalizes and computes deterministic HMAC-SHA256 digests for voucher codes.
type Hasher struct {
	secret []byte
}

// NewHasher creates a Hasher after validating the HMAC secret.
func NewHasher(secret []byte) (*Hasher, error) {
	if len(secret) == 0 {
		return nil, errEmptyHMACKey
	}
	copied := make([]byte, len(secret))
	copy(copied, secret)
	return &Hasher{secret: copied}, nil
}

// Normalize trims surrounding whitespace and uppercases the voucher code.
func Normalize(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

// Hash returns the lowercase 64-character hex HMAC-SHA256 digest of the normalized code.
func (h *Hasher) Hash(raw string) string {
	mac := hmac.New(sha256.New, h.secret)
	_, _ = mac.Write([]byte(Normalize(raw)))
	return hex.EncodeToString(mac.Sum(nil))
}

// Cipher encrypts and decrypts readable voucher codes using AES-256-GCM.
type Cipher struct {
	aead cipher.AEAD
}

// NewCipher constructs an AES-256-GCM Cipher from a 32-byte key.
func NewCipher(key []byte) (*Cipher, error) {
	if len(key) != aes256KeyBytes {
		return nil, errInvalidAESKey
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// Encrypt seals plaintext into nonce || ciphertext bytes.
func (c *Cipher) Encrypt(plaintext string) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return c.aead.Seal(nonce, nonce, []byte(plaintext), nil), nil
}

// Decrypt opens nonce || ciphertext bytes back into the voucher code.
func (c *Cipher) Decrypt(payload []byte) (string, error) {
	nonceSize := c.aead.NonceSize()
	if len(payload) < nonceSize {
		return "", errInvalidPayload
	}
	nonce, ciphertext := payload[:nonceSize], payload[nonceSize:]
	plaintext, err := c.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func randomSegment(length int) (string, error) {
	maxVal := big.NewInt(int64(len(codeAlphabet)))
	var b strings.Builder
	b.Grow(length)
	for range length {
		n, err := rand.Int(rand.Reader, maxVal)
		if err != nil {
			return "", err
		}
		b.WriteByte(codeAlphabet[n.Int64()])
	}
	return b.String(), nil
}

// GenerateCode produces a human-readable uppercase voucher code like FVH-XXXX-XXXX-XXXX.
func GenerateCode(prefix string) (string, error) {
	cleanPrefix := Normalize(prefix)
	if cleanPrefix == "" {
		return "", errEmptyPrefix
	}
	parts := make([]string, 0, segmentCount+1)
	parts = append(parts, cleanPrefix)
	for range segmentCount {
		seg, err := randomSegment(segmentLength)
		if err != nil {
			return "", err
		}
		parts = append(parts, seg)
	}
	return strings.Join(parts, "-"), nil
}
