package pagination_test

import (
	"testing"
	"time"

	"goproject/pkg/pagination"
)

func TestEncodeAndDecodeCursor(t *testing.T) {
	ts := time.Date(2026, 11, 25, 12, 0, 0, 0, time.FixedZone("WIB", 7*3600))

	tests := []struct {
		name     string
		cursor   pagination.Cursor
		raw      string
		wantErr  bool
		roundTrp bool
	}{
		{
			name: "success - roundtrip cursor",
			cursor: pagination.Cursor{
				Timestamp: ts,
				ID:        "C-1001",
			},
			wantErr:  false,
			roundTrp: true,
		},
		{
			name:    "error - invalid base64",
			raw:     "!!!not-valid-base64!!!",
			wantErr: true,
		},
		{
			name:    "error - invalid json payload",
			raw:     "bm90LWpzb24",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := tt.raw
			if tt.roundTrp {
				var err error
				raw, err = pagination.EncodeCursor(tt.cursor)
				if err != nil {
					t.Fatalf("unexpected encode error: %v", err)
				}
			}

			got, err := pagination.DecodeCursor(raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr=%v, got err=%v", tt.wantErr, err)
			}
			if tt.wantErr {
				return
			}
			if got.ID != tt.cursor.ID || !got.Timestamp.Equal(tt.cursor.Timestamp) {
				t.Fatalf("expected (%v, %s), got (%v, %s)", tt.cursor.Timestamp, tt.cursor.ID, got.Timestamp, got.ID)
			}
		})
	}
}
