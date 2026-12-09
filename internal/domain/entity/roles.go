package entity

import "time"

type Role struct {
	ID          uint64
	RoleCode    string
	RoleName    string
	Description *string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
