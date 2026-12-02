package entity

import "goproject/domain/enum"

// Actor represents the authenticated user extracted from server session context.
type Actor struct {
	UserID string
	Role   enum.Role
}
