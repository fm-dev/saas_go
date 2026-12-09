package entity

import "time"

type User struct {
	ID           uint64
	Username     string
	FullName     string
	Email        *string
	PasswordHash string
	PhoneNumber  *string
	Role         string
	IsActive     bool
	CreatedAt    time.Time
	CreatedBy    *string
	UpdatedAt    *time.Time
	UpdatedBy    *string
	DeletedAt    *time.Time
	DeletedBy    *string
	LastLoginAt  time.Time
	RoleID       *uint64
}
