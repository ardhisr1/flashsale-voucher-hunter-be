package idempotency_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"goproject/pkg/errs"
	"goproject/pkg/idempotency"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type fakeRow struct {
	scanFn func(dest ...any) error
}

func (r fakeRow) Scan(dest ...any) error {
	return r.scanFn(dest...)
}

type fakeTx struct {
	pgx.Tx
	execFn     func(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	queryRowFn func(ctx context.Context, sql string, args ...any) pgx.Row
}

func (t fakeTx) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	if t.execFn != nil {
		return t.execFn(ctx, sql, arguments...)
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (t fakeTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return t.queryRowFn(ctx, sql, args...)
}

func TestBuildFingerprint(t *testing.T) {
	f1 := idempotency.BuildFingerprint("post", "/api/v1/campaigns/C-1001/claims", nil)
	f2 := idempotency.BuildFingerprint("POST", "/api/v1/campaigns/C-1001/claims", nil)
	f3 := idempotency.BuildFingerprint("POST", "/api/v1/campaigns/C-1002/claims", nil)

	if f1 != f2 {
		t.Fatalf("expected method-insensitive canonical fingerprint match, got %s != %s", f1, f2)
	}
	if f1 == f3 {
		t.Fatal("expected different paths to produce different fingerprints")
	}
}

func TestReserve(t *testing.T) {
	fp := idempotency.BuildFingerprint("POST", "/api/v1/campaigns/C-1001/claims", nil)
	in := idempotency.ReserveInput{
		ActorID:     "U-2001",
		Operation:   "CLAIM_VOUCHER",
		Key:         "clm-rani-c1001-20261125-01",
		Fingerprint: fp,
	}

	tests := []struct {
		name        string
		tx          pgx.Tx
		wantOwned   bool
		wantReplay  bool
		expectedErr error
	}{
		{
			name: "success - new key acquired",
			tx: fakeTx{
				queryRowFn: func(_ context.Context, _ string, _ ...any) pgx.Row {
					return fakeRow{scanFn: func(dest ...any) error {
						*(dest[0].(*string)) = "IDM-1"
						return nil
					}}
				},
			},
			wantOwned: true,
		},
		{
			name: "error - lock timeout returns REQUEST_IN_PROGRESS",
			tx: fakeTx{
				queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
					if strings.Contains(sql, "INSERT INTO idempotencies") {
						return fakeRow{scanFn: func(_ ...any) error { return pgx.ErrNoRows }}
					}
					return fakeRow{scanFn: func(_ ...any) error { return &pgconn.PgError{Code: "55P03"} }}
				},
			},
			expectedErr: errs.ErrRequestInProgress,
		},
		{
			name: "error - different fingerprint returns IDEMPOTENCY_CONFLICT",
			tx: fakeTx{
				queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
					if strings.Contains(sql, "INSERT INTO idempotencies") {
						return fakeRow{scanFn: func(_ ...any) error { return pgx.ErrNoRows }}
					}
					return fakeRow{scanFn: func(dest ...any) error {
						status := 201
						*(dest[0].(*string)) = "IDM-1"
						*(dest[1].(*string)) = "other-fingerprint"
						*(dest[2].(*string)) = "COMPLETED"
						*(dest[3].(**int)) = &status
						*(dest[4].(*[]byte)) = []byte(`{"code":"CLAIM_CREATED"}`)
						*(dest[5].(*string)) = "V-5001"
						*(dest[6].(*bool)) = false
						return nil
					}}
				},
			},
			expectedErr: errs.ErrIdempotencyConflict,
		},
		{
			name: "success - completed record returns stored replay",
			tx: fakeTx{
				queryRowFn: func(_ context.Context, sql string, _ ...any) pgx.Row {
					if strings.Contains(sql, "INSERT INTO idempotencies") {
						return fakeRow{scanFn: func(_ ...any) error { return pgx.ErrNoRows }}
					}
					return fakeRow{scanFn: func(dest ...any) error {
						status := 201
						*(dest[0].(*string)) = "IDM-1"
						*(dest[1].(*string)) = fp
						*(dest[2].(*string)) = "COMPLETED"
						*(dest[3].(**int)) = &status
						*(dest[4].(*[]byte)) = []byte(`{"code":"CLAIM_CREATED"}`)
						*(dest[5].(*string)) = "V-5001"
						*(dest[6].(*bool)) = false
						return nil
					}}
				},
			},
			wantOwned:  false,
			wantReplay: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := idempotency.Reserve(context.Background(), tt.tx, in)
			if tt.expectedErr != nil {
				if !errors.Is(err, tt.expectedErr) {
					t.Fatalf("expected %v, got %v", tt.expectedErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Owned != tt.wantOwned {
				t.Fatalf("expected Owned=%v, got %v", tt.wantOwned, res.Owned)
			}
			if tt.wantReplay && res.Stored == nil {
				t.Fatal("expected stored outcome for replay")
			}
		})
	}
}
