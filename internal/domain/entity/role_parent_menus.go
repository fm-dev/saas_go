package entity

import "time"

type RoleParentMenu struct {
	ID           uint64
	RoleID       uint64
	ParentMenuID uint64
	CreatedAt    time.Time
}
