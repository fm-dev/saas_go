package dto

import "time"

type UserListInput struct {
	PageSize int
	Page     int
	Status   *bool
	Filter   string
}

type UserListItem struct {
	UserSummary
	CreatedAt time.Time
	UpdatedAt *time.Time
}

type UserListResult struct {
	Items []UserListItem
	Total int64
}

type LoginInput struct {
	Username string
	Password string
}

type UserCredentials struct {
	ID           uint64
	PasswordHash string
}

type RegisterUserInput struct {
	Username string
	FullName string
	Email    string
	Password string
}

type UserSummary struct {
	ID       uint64
	Username string
	FullName string
	RoleCode *string
}
