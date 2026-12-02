package entity

import "time"

// Session is an active login session identified by an opaque cookie token.
type Session struct {
	Token     string
	UserID    string
	ExpiresAt time.Time
}

// Active reports whether the session has not expired.
func (s Session) Active(now time.Time) bool {
	return now.Before(s.ExpiresAt)
}
