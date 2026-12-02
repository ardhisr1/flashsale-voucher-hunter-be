package entity

import (
	"time"

	"goproject/domain/enum"
)

// Idempotency is a reserved redemption intent persisted in the idempotencies table.
type Idempotency struct {
	ID             string
	ActorID        string
	Operation      string
	Key            string
	Fingerprint    string
	Status         enum.IdempotencyStatus
	ResponseStatus int
	ResponseBody   []byte
	ResourceID     string
	ExpiresAt      time.Time
	UpdatedAt      time.Time
}
