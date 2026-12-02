package enum

// IdempotencyStatus is the persisted intent status, mirroring the idempotencies.status check constraint.
type IdempotencyStatus string

const (
	IdempotencyStatusInProgress IdempotencyStatus = "IN_PROGRESS"
	IdempotencyStatusCompleted  IdempotencyStatus = "COMPLETED"
)

// Valid reports whether the status is one of the known values.
func (s IdempotencyStatus) Valid() bool {
	return s == IdempotencyStatusInProgress || s == IdempotencyStatusCompleted
}
