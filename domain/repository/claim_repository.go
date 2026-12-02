package repository

import (
	"context"
	"time"

	"goproject/domain/entity"
)

// ClaimParams carries the validated inputs for executing an idempotent claim transaction.
type ClaimParams struct {
	CampaignID     string
	CustomerID     string
	IdempotencyKey string
	Fingerprint    string
	RequestID      string
}

// ClaimExecutionResult describes the committed outcome of a claim attempt.
type ClaimExecutionResult struct {
	Voucher    entity.Voucher
	Replayed   bool
	ServerTime time.Time
}

// ClaimRepository defines the atomic transactional claim operation.
type ClaimRepository interface {
	ExecuteClaim(ctx context.Context, params ClaimParams) (ClaimExecutionResult, error)
}
