package entity

import "goproject/domain/enum"

// User is an authenticated principal resolved from the sessions table.
type User struct {
	ID    string
	Name  string
	Email string
	Role  enum.UserRole
}
