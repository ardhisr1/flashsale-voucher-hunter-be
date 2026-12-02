package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"goproject/pkg/errs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	statusInProgress   = "IN_PROGRESS"
	statusCompleted    = "COMPLETED"
	lockTimeoutSQL     = "SET LOCAL lock_timeout = '150ms'"
	sqlStateLockNotAvl = "55P03"
)

// ReserveInput describes an idempotent operation attempt.
type ReserveInput struct {
	ActorID     string
	Operation   string
	Key         string
	Fingerprint string
}

// StoredOutcome represents a previously completed idempotent response.
type StoredOutcome struct {
	ResponseStatus int
	ResponseBody   []byte
	ResourceID     string
}

// ReserveResult reports whether the caller owns execution or must replay/reject.
type ReserveResult struct {
	Owned  bool
	RowID  string
	Stored *StoredOutcome
}

// BuildFingerprint produces a canonical SHA-256 hex digest for method, path, and body.
func BuildFingerprint(method, path string, canonicalBody []byte) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s", strings.ToUpper(method), path, string(canonicalBody))))
	return hex.EncodeToString(sum[:])
}

func isLockTimeout(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == sqlStateLockNotAvl
	}
	return false
}

func handleExistingRecord(ctx context.Context, tx pgx.Tx, in ReserveInput) (ReserveResult, error) {
	if _, err := tx.Exec(ctx, lockTimeoutSQL); err != nil {
		return ReserveResult{}, err
	}

	const selectSQL = `
		SELECT id, fingerprint, status, response_status, response_body, COALESCE(resource_id, ''), (expires_at <= clock_timestamp()) AS expired
		FROM idempotencies
		WHERE actor_id = $1 AND operation = $2 AND key = $3
		FOR UPDATE`

	var (
		id             string
		fingerprint    string
		status         string
		responseStatus *int
		responseBody   []byte
		resourceID     string
		expired        bool
	)

	err := tx.QueryRow(ctx, selectSQL, in.ActorID, in.Operation, in.Key).Scan(
		&id, &fingerprint, &status, &responseStatus, &responseBody, &resourceID, &expired,
	)
	if err != nil {
		if isLockTimeout(err) {
			return ReserveResult{}, errs.ErrRequestInProgress
		}
		return ReserveResult{}, err
	}

	if expired {
		const resetSQL = `
			UPDATE idempotencies
			SET fingerprint = $2, status = 'IN_PROGRESS', response_status = NULL, response_body = NULL, resource_id = NULL,
			    expires_at = clock_timestamp() + interval '24 hours', updated_at = clock_timestamp()
			WHERE id = $1`
		if _, err := tx.Exec(ctx, resetSQL, id, in.Fingerprint); err != nil {
			return ReserveResult{}, err
		}
		return ReserveResult{Owned: true, RowID: id}, nil
	}

	if fingerprint != in.Fingerprint {
		return ReserveResult{}, errs.ErrIdempotencyConflict
	}

	if status == statusInProgress {
		return ReserveResult{}, errs.ErrRequestInProgress
	}

	if status == statusCompleted && responseStatus != nil {
		return ReserveResult{
			Owned: false,
			RowID: id,
			Stored: &StoredOutcome{
				ResponseStatus: *responseStatus,
				ResponseBody:   responseBody,
				ResourceID:     resourceID,
			},
		}, nil
	}

	return ReserveResult{}, errs.ErrRequestInProgress
}

// Reserve attempts to acquire an idempotency slot inside the caller's database transaction.
func Reserve(ctx context.Context, tx pgx.Tx, in ReserveInput) (ReserveResult, error) {
	rowID := "IDM-" + uuid.NewString()
	const insertSQL = `
		INSERT INTO idempotencies (id, actor_id, operation, key, fingerprint, status, expires_at)
		VALUES ($1, $2, $3, $4, $5, 'IN_PROGRESS', clock_timestamp() + interval '24 hours')
		ON CONFLICT (actor_id, operation, key) DO NOTHING
		RETURNING id`

	var insertedID string
	err := tx.QueryRow(ctx, insertSQL, rowID, in.ActorID, in.Operation, in.Key, in.Fingerprint).Scan(&insertedID)
	if err == nil {
		return ReserveResult{Owned: true, RowID: insertedID}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return ReserveResult{}, err
	}

	return handleExistingRecord(ctx, tx, in)
}

// Complete stores the final HTTP status and JSON body on an owned idempotency record.
func Complete(ctx context.Context, tx pgx.Tx, rowID string, out StoredOutcome) error {
	const updateSQL = `
		UPDATE idempotencies
		SET status = 'COMPLETED', response_status = $2, response_body = $3::jsonb, resource_id = NULLIF($4, ''), updated_at = clock_timestamp()
		WHERE id = $1`
	_, err := tx.Exec(ctx, updateSQL, rowID, out.ResponseStatus, string(out.ResponseBody), out.ResourceID)
	return err
}
