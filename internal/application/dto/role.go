package dto

type CreateRoleInput struct {
	RoleCode    string  `json:"role_code"`
	RoleName    string  `json:"role_name"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

type RoleResult struct {
	ID          uint64  `json:"id"`
	RoleCode    string  `json:"role_code"`
	RoleName    string  `json:"role_name"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
}

type GrantParentMenuInput struct {
	RoleID       uint64 `json:"role_id"`
	ParentMenuID uint64 `json:"parent_menu_id"`
}

type GrantParentMenuResult struct {
	ID uint64 `json:"id"`
	GrantParentMenuInput
}
