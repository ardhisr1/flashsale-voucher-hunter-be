package entity

import "time"

// Activity represents an audit log record persisted in the activities table.
type Activity struct {
	ID         string
	ActorID    string
	MerchantID *string
	OutletID   *string
	Action     string
	ResourceID *string
	ResultCode string
	RequestID  string
	OccurredAt time.Time
}
