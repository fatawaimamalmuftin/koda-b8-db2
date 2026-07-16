package user

import "time"

type User struct {
	ID           int
	FullName     string
	Username     string
	Email        string
	PasswordHash string
	RoleID       int
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}