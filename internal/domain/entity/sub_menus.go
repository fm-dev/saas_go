package entity

import "time"

type SubMenu struct {
	ID           uint64
	ParentMenuID uint64
	MenuCode     string
	MenuName     string
	Path         string
	Icon         *string
	SortOrder    int32
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
