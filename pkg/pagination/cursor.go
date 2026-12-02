package pagination

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var errInvalidCursor = errors.New("invalid pagination cursor")

// Cursor represents an opaque keyset pagination marker.
type Cursor struct {
	Timestamp time.Time `json:"t"`
	ID        string    `json:"id"`
}

// EncodeCursor serializes a Cursor to an opaque URL-safe base64 token.
func EncodeCursor(c Cursor) (string, error) {
	if strings.TrimSpace(c.ID) == "" || c.Timestamp.IsZero() {
		return "", errInvalidCursor
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

// DecodeCursor deserializes an opaque cursor token and validates its fields.
func DecodeCursor(raw string) (Cursor, error) {
	if strings.TrimSpace(raw) == "" {
		return Cursor{}, errInvalidCursor
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return Cursor{}, errInvalidCursor
	}
	var c Cursor
	if err := json.Unmarshal(decoded, &c); err != nil {
		return Cursor{}, errInvalidCursor
	}
	if strings.TrimSpace(c.ID) == "" || c.Timestamp.IsZero() {
		return Cursor{}, errInvalidCursor
	}
	return c, nil
}
