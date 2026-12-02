package pagination

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ErrInvalidCursor is returned when a cursor cannot be decoded or is malformed.
var ErrInvalidCursor = errors.New("invalid pagination cursor")

// MaxCursorLength bounds the accepted opaque cursor size before decoding.
const MaxCursorLength = 512

// Cursor is an opaque keyset continuation token.
// It carries the sort key of the last item on the previous page:
// (AfterClaimedAt, AfterID) with claimed_at DESC, id DESC ordering.
type Cursor struct {
	AfterClaimedAt time.Time `json:"c"`
	AfterID        string    `json:"i"`
}

// Encode serializes the cursor into an opaque URL-safe string.
func Encode(c Cursor) (string, error) {
	raw, err := json.Marshal(c)
	if err != nil {
		return "", fmt.Errorf("encode cursor: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// Decode parses an opaque cursor produced by Encode.
// Returns ErrInvalidCursor for empty, oversized, or malformed values.
func Decode(value string) (Cursor, error) {
	if value == "" || len(value) > MaxCursorLength {
		return Cursor{}, ErrInvalidCursor
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return Cursor{}, ErrInvalidCursor
	}
	var c Cursor
	if err := json.Unmarshal(raw, &c); err != nil {
		return Cursor{}, ErrInvalidCursor
	}
	if c.AfterID == "" || c.AfterClaimedAt.IsZero() {
		return Cursor{}, ErrInvalidCursor
	}
	return c, nil
}
