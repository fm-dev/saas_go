package user

import (
	"time"

	"saas-go/internal/application/dto"
)

const (
	CodeInvalidRegistrationBody = "SAAS-USR-400"
	CodeInvalidRegistrationData = "SAAS-USR-401"
	CodeInvalidListQuery        = "SAAS-USR-402"
	CodeUserAlreadyExists       = "SAAS-USR-409"
	CodeBodyTooLarge            = "SAAS-USR-413"
	CodeListFailed              = "SAAS-USR-500"
	CodeRegistrationFailed      = "SAAS-USR-501"
)

type Response struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
}

func FromSummary(summary dto.UserSummary) Response {
	return Response(summary)
}

type ListItem struct {
	Response
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

func FromList(items []dto.UserListItem) []ListItem {
	users := make([]ListItem, 0, len(items))
	for _, item := range items {
		users = append(users, ListItem{
			Response: FromSummary(item.UserSummary), CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
		})
	}
	return users
}
