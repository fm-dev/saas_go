package entity

import "time"

type ParentMenu struct {
	ID        uint64
	MenuCode  string
	MenuName  string
	Icon      *string
	SortOrder int32
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
