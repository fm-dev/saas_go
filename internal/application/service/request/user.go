package request

import "saas-go/internal/application/dto"

type UserListQuery struct {
	PageSize int    `form:"pageSize" binding:"required,min=1,max=100"`
	Page     int    `form:"page" binding:"required,min=1"`
	Status   *bool  `form:"status"`
	Filter   string `form:"filter" binding:"max=150"`
}

type RegisterUserBody struct {
	Username string `json:"username"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (body RegisterUserBody) Input() dto.RegisterUserInput {
	return dto.RegisterUserInput(body)
}
