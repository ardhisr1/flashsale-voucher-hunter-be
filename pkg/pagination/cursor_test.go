package pagination_test

import (
	"encoding/base64"
	"testing"
	"time"

	"goproject/pkg/pagination"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCursorEncodeDecode(t *testing.T) {
	tests := []struct {
		name    string
		cursor  pagination.Cursor
		wantErr bool
	}{
		{
			name:    "success - roundtrip with claimed time and id",
			cursor:  pagination.Cursor{AfterClaimedAt: time.Date(2026, 11, 25, 5, 0, 0, 0, time.UTC), AfterID: "V-5001"},
			wantErr: false,
		},
		{
			name:    "success - roundtrip with nano precision time",
			cursor:  pagination.Cursor{AfterClaimedAt: time.Date(2026, 11, 25, 5, 0, 0, 123456789, time.UTC), AfterID: "V-9999"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := pagination.Encode(tt.cursor)
			require.NoError(t, err)

			decoded, err := pagination.Decode(encoded)
			require.NoError(t, err)
			assert.Equal(t, tt.cursor, decoded)
		})
	}
}

func TestDecode(t *testing.T) {
	garbageJSON := base64.RawURLEncoding.EncodeToString([]byte("not-json"))
	missingID := base64.RawURLEncoding.EncodeToString([]byte(`{"c":"2026-11-25T05:00:00Z"}`))

	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{
			name:    "error - empty value",
			value:   "",
			wantErr: true,
		},
		{
			name:    "error - malformed base64",
			value:   "!!!not-base64!!!",
			wantErr: true,
		},
		{
			name:    "error - valid base64 but garbage json",
			value:   garbageJSON,
			wantErr: true,
		},
		{
			name:    "error - json missing after id",
			value:   missingID,
			wantErr: true,
		},
		{
			name:    "error - oversized value",
			value:   base64.RawURLEncoding.EncodeToString(make([]byte, 1024)),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := pagination.Decode(tt.value)
			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, pagination.ErrInvalidCursor)
				return
			}
			require.NoError(t, err)
		})
	}
}
