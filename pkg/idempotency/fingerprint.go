package idempotency

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Fingerprint derives the canonical SHA-256 intent fingerprint from ordered string parts.
// The same intent retry must always produce the same ordered parts.
func Fingerprint(parts ...string) string {
	joined := strings.Join(parts, "\n")
	digest := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(digest[:])
}
