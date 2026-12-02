package idempotency_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"goproject/pkg/idempotency"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func reservationInput(fingerprint string) idempotency.Input {
	return idempotency.Input{
		ActorID:     "U-3001",
		Operation:   "REDEEM_VOUCHER",
		Key:         "rdm-dewi-v5001-20261125-01",
		Fingerprint: fingerprint,
	}
}

func anyArgs(n int) []any {
	args := make([]any, n)
	for i := range args {
		args[i] = pgxmock.AnyArg()
	}
	return args
}

func intentColumns() []string {
	return []string{"fingerprint", "status", "response_status", "response_body", "resource_id", "updated_at"}
}

func TestStoreReserve(t *testing.T) {
	const fingerprint = "fp-hash"

	tests := []struct {
		name            string
		input           idempotency.Input
		setup           func(mock pgxmock.PgxConnIface)
		expected        idempotency.Reservation
		wantErr         bool
		wantErrSentinel error
	}{
		{
			name:  "reserved - new intent inserted",
			input: reservationInput(fingerprint),
			setup: func(mock pgxmock.PgxConnIface) {
				mock.ExpectExec("INSERT INTO idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnResult(pgxmock.NewResult("INSERT", 1))
			},
			expected: idempotency.Reservation{State: idempotency.StateReserved},
			wantErr:  false,
		},
		{
			name:  "replay - completed outcome returned",
			input: reservationInput(fingerprint),
			setup: func(mock pgxmock.PgxConnIface) {
				mock.ExpectExec("INSERT INTO idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnResult(pgxmock.NewResult("INSERT", 0))
				mock.ExpectQuery("SELECT fingerprint, status").
					WithArgs(anyArgs(3)...).
					WillReturnRows(pgxmock.NewRows(intentColumns()).
						AddRow(fingerprint, "COMPLETED", 201, []byte(`{"id":"R-7001"}`), "R-7001", time.Now()))
			},
			expected: idempotency.Reservation{
				State:          idempotency.StateReplay,
				ResponseStatus: 201,
				ResponseBody:   []byte(`{"id":"R-7001"}`),
				ResourceID:     "R-7001",
			},
			wantErr: false,
		},
		{
			name:  "conflict - same key different fingerprint",
			input: reservationInput(fingerprint),
			setup: func(mock pgxmock.PgxConnIface) {
				mock.ExpectExec("INSERT INTO idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnResult(pgxmock.NewResult("INSERT", 0))
				mock.ExpectQuery("SELECT fingerprint, status").
					WithArgs(anyArgs(3)...).
					WillReturnRows(pgxmock.NewRows(intentColumns()).
						AddRow("different-fingerprint", "COMPLETED", 201, []byte(`{}`), "R-7001", time.Now()))
			},
			expected: idempotency.Reservation{State: idempotency.StateConflict},
			wantErr:  false,
		},
		{
			name:  "in progress - fresh intent blocks key",
			input: reservationInput(fingerprint),
			setup: func(mock pgxmock.PgxConnIface) {
				mock.ExpectExec("INSERT INTO idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnResult(pgxmock.NewResult("INSERT", 0))
				mock.ExpectQuery("SELECT fingerprint, status").
					WithArgs(anyArgs(3)...).
					WillReturnRows(pgxmock.NewRows(intentColumns()).
						AddRow(fingerprint, "IN_PROGRESS", 0, []byte(`{}`), "", time.Now()))
			},
			expected: idempotency.Reservation{State: idempotency.StateInProgress},
			wantErr:  false,
		},
		{
			name:  "reserved - stale in progress intent taken over",
			input: reservationInput(fingerprint),
			setup: func(mock pgxmock.PgxConnIface) {
				mock.ExpectExec("INSERT INTO idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnResult(pgxmock.NewResult("INSERT", 0))
				mock.ExpectQuery("SELECT fingerprint, status").
					WithArgs(anyArgs(3)...).
					WillReturnRows(pgxmock.NewRows(intentColumns()).
						AddRow(fingerprint, "IN_PROGRESS", 0, []byte(`{}`), "", time.Now().Add(-11*time.Minute)))
				mock.ExpectExec("UPDATE idempotencies").
					WithArgs(anyArgs(5)...).
					WillReturnResult(pgxmock.NewResult("UPDATE", 1))
			},
			expected: idempotency.Reservation{State: idempotency.StateReserved},
			wantErr:  false,
		},
		{
			name:  "error - insert fails",
			input: reservationInput(fingerprint),
			setup: func(mock pgxmock.PgxConnIface) {
				mock.ExpectExec("INSERT INTO idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnError(errors.New("db down"))
			},
			wantErr: true,
		},
		{
			name:  "error - retry insert conflicted again",
			input: reservationInput(fingerprint),
			setup: func(mock pgxmock.PgxConnIface) {
				mock.ExpectExec("INSERT INTO idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnResult(pgxmock.NewResult("INSERT", 0))
				mock.ExpectQuery("SELECT fingerprint, status").
					WithArgs(anyArgs(3)...).
					WillReturnError(pgx.ErrNoRows)
				mock.ExpectExec("INSERT INTO idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnResult(pgxmock.NewResult("INSERT", 0))
			},
			wantErr:         true,
			wantErrSentinel: idempotency.ErrReserveFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock, err := pgxmock.NewConn()
			require.NoError(t, err)
			tt.setup(mock)

			store := idempotency.NewStore(mock)
			reservation, err := store.Reserve(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrSentinel != nil {
					assert.ErrorIs(t, err, tt.wantErrSentinel)
				}
				assert.NoError(t, mock.ExpectationsWereMet())
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expected, reservation)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestStoreSaveOutcome(t *testing.T) {
	outcome := idempotency.Outcome{
		ActorID:        "U-3001",
		Operation:      "REDEEM_VOUCHER",
		Key:            "rdm-dewi-v5001-20261125-01",
		ResponseStatus: 201,
		ResponseBody:   []byte(`{"id":"R-7001"}`),
		ResourceID:     "R-7001",
	}

	tests := []struct {
		name    string
		outcome idempotency.Outcome
		setup   func(mock pgxmock.PgxConnIface)
		wantErr bool
	}{
		{
			name:    "success - outcome persisted",
			outcome: outcome,
			setup: func(mock pgxmock.PgxConnIface) {
				mock.ExpectExec("UPDATE idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnResult(pgxmock.NewResult("UPDATE", 1))
			},
			wantErr: false,
		},
		{
			name:    "error - intent row missing",
			outcome: outcome,
			setup: func(mock pgxmock.PgxConnIface) {
				mock.ExpectExec("UPDATE idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnResult(pgxmock.NewResult("UPDATE", 0))
			},
			wantErr: true,
		},
		{
			name:    "error - database failure",
			outcome: outcome,
			setup: func(mock pgxmock.PgxConnIface) {
				mock.ExpectExec("UPDATE idempotencies").
					WithArgs(anyArgs(6)...).
					WillReturnError(errors.New("db down"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock, err := pgxmock.NewConn()
			require.NoError(t, err)
			tt.setup(mock)

			store := idempotency.NewStore(mock)
			err = store.SaveOutcome(context.Background(), tt.outcome)

			if tt.wantErr {
				require.Error(t, err)
				assert.NoError(t, mock.ExpectationsWereMet())
				return
			}
			require.NoError(t, err)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
