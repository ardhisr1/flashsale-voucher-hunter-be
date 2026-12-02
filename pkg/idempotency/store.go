package idempotency

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	// DefaultTTL is the retention of a stored outcome per the contract draft (24 hours).
	DefaultTTL = 24 * time.Hour
	// DefaultStaleAfter bounds how long an IN_PROGRESS intent may block a matching key
	// before a retry may take it over (crashed handler recovery).
	DefaultStaleAfter = 10 * time.Minute
)

// State is the outcome of reserving an idempotency intent.
type State int

const (
	// StateReserved means the caller owns the intent and must proceed with the operation.
	StateReserved State = iota
	// StateReplay means a completed outcome exists and must be replayed without side effects.
	StateReplay
	// StateInProgress means a fresh intent with the same key is still processing.
	StateInProgress
	// StateConflict means the key was previously used with a different fingerprint.
	StateConflict
)

// ErrReserveFailed is returned when the intent cannot be reserved after a conflicting race.
var ErrReserveFailed = errors.New("failed to reserve idempotency intent")

// Input identifies the idempotency intent. Zero TTL/StaleAfter fall back to the defaults.
type Input struct {
	ActorID     string
	Operation   string
	Key         string
	Fingerprint string
	TTL         time.Duration
	StaleAfter  time.Duration
}

// Reservation carries the reserve result. Response fields are set only for StateReplay.
type Reservation struct {
	State          State
	ResponseStatus int
	ResponseBody   []byte
	ResourceID     string
}

// Outcome is the final result to persist for the intent.
type Outcome struct {
	ActorID        string
	Operation      string
	Key            string
	ResponseStatus int
	ResponseBody   []byte
	ResourceID     string
}

// Store is the PostgreSQL-native idempotency store backed by the idempotencies table.
type Store struct {
	fallback DBTX
}

// NewStore creates a store with the given default database handle used when
// the context carries no transaction.
func NewStore(fallback DBTX) *Store {
	return &Store{fallback: fallback}
}

// Reserve claims the intent for the given input within the caller transaction.
// It must be called inside the operation transaction so the row lock and the
// intent insert commit atomically with the operation itself.
func (s *Store) Reserve(ctx context.Context, in Input) (Reservation, error) {
	db := DBFromContext(ctx, s.fallback)

	ttl := in.TTL
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	staleAfter := in.StaleAfter
	if staleAfter <= 0 {
		staleAfter = DefaultStaleAfter
	}

	inserted, err := insertIntent(ctx, db, in, ttl)
	if err != nil {
		return Reservation{}, fmt.Errorf("idempotency reserve: %w", err)
	}
	if inserted {
		return Reservation{State: StateReserved}, nil
	}

	row, err := selectIntentForUpdate(ctx, db, in)
	if errors.Is(err, pgx.ErrNoRows) {
		// The conflicting intent vanished between insert conflict and select;
		// retry the insert exactly once to claim the freed key.
		inserted, retryErr := insertIntent(ctx, db, in, ttl)
		if retryErr != nil {
			return Reservation{}, fmt.Errorf("idempotency reserve retry: %w", retryErr)
		}
		if !inserted {
			return Reservation{}, ErrReserveFailed
		}
		return Reservation{State: StateReserved}, nil
	}
	if err != nil {
		return Reservation{}, fmt.Errorf("idempotency reserve: %w", err)
	}

	if row.Fingerprint != in.Fingerprint {
		return Reservation{State: StateConflict}, nil
	}
	if row.Status == "COMPLETED" {
		return Reservation{
			State:          StateReplay,
			ResponseStatus: row.ResponseStatus,
			ResponseBody:   row.ResponseBody,
			ResourceID:     row.ResourceID,
		}, nil
	}

	// IN_PROGRESS intent: take it over when stale, otherwise report in progress.
	if time.Since(row.UpdatedAt) > staleAfter {
		if err := takeoverIntent(ctx, db, in, ttl); err != nil {
			return Reservation{}, fmt.Errorf("idempotency reserve takeover: %w", err)
		}
		return Reservation{State: StateReserved}, nil
	}
	return Reservation{State: StateInProgress}, nil
}

// SaveOutcome persists the final result for the intent inside the caller transaction.
// A nil/empty ResponseBody stores NULL so rejected intents may omit a snapshot.
func (s *Store) SaveOutcome(ctx context.Context, in Outcome) error {
	db := DBFromContext(ctx, s.fallback)

	var body any
	if len(in.ResponseBody) > 0 {
		body = string(in.ResponseBody)
	}

	tag, err := db.Exec(ctx, `
		UPDATE idempotencies SET
			status = 'COMPLETED',
			response_status = $4,
			response_body = $5::jsonb,
			resource_id = NULLIF($6, ''),
			updated_at = now()
		WHERE actor_id = $1 AND operation = $2 AND key = $3
	`, in.ActorID, in.Operation, in.Key, in.ResponseStatus, body, in.ResourceID)
	if err != nil {
		return fmt.Errorf("idempotency save outcome: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrReserveFailed
	}
	return nil
}

type intentRow struct {
	Fingerprint    string
	Status         string
	ResponseStatus int
	ResponseBody   []byte
	ResourceID     string
	UpdatedAt      time.Time
}

func insertIntent(ctx context.Context, db DBTX, in Input, ttl time.Duration) (bool, error) {
	tag, err := db.Exec(ctx, `
		INSERT INTO idempotencies
			(id, actor_id, operation, key, fingerprint, status, expires_at, created_at, updated_at)
		VALUES
			($1, $2, $3, $4, $5, 'IN_PROGRESS', now() + make_interval(secs => $6), now(), now())
		ON CONFLICT (actor_id, operation, key) DO NOTHING
	`, uuid.NewString(), in.ActorID, in.Operation, in.Key, in.Fingerprint, ttl.Seconds())
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func selectIntentForUpdate(ctx context.Context, db DBTX, in Input) (intentRow, error) {
	var row intentRow
	err := db.QueryRow(ctx, `
		SELECT fingerprint, status, COALESCE(response_status, 0), COALESCE(response_body, '{}'::jsonb), COALESCE(resource_id, ''), updated_at
		FROM idempotencies
		WHERE actor_id = $1 AND operation = $2 AND key = $3
		FOR UPDATE
	`, in.ActorID, in.Operation, in.Key).Scan(
		&row.Fingerprint,
		&row.Status,
		&row.ResponseStatus,
		&row.ResponseBody,
		&row.ResourceID,
		&row.UpdatedAt,
	)
	return row, err
}

func takeoverIntent(ctx context.Context, db DBTX, in Input, ttl time.Duration) error {
	tag, err := db.Exec(ctx, `
		UPDATE idempotencies SET
			fingerprint = $4,
			status = 'IN_PROGRESS',
			response_status = NULL,
			response_body = NULL,
			resource_id = NULL,
			expires_at = now() + make_interval(secs => $5),
			updated_at = now()
		WHERE actor_id = $1 AND operation = $2 AND key = $3
	`, in.ActorID, in.Operation, in.Key, in.Fingerprint, ttl.Seconds())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrReserveFailed
	}
	return nil
}
