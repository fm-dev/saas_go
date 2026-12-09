package errors

import "errors"

var (
	ErrInvalidRoleFields      = errors.New("role_code must contain 1 to 50 characters and role_name must contain 1 to 100 characters")
	ErrInvalidRoleDescription = errors.New("description must contain at most 255 characters")
	ErrInvalidRoleGrant       = errors.New("role_id and parent_menu_id must be positive integers")
	ErrRoleCodeExists         = errors.New("role_code already exists")
	ErrInvalidRoleCode        = errors.New("roleCode must contain 1 to 50 characters")
	ErrRoleNotFound           = errors.New("role not found")
	ErrRoleGrantExists        = errors.New("role already has access to this parent menu")
)

var (
	ErrInvalidUsername    = errors.New("username must contain 3 to 50 letters, digits, underscores, dots, or hyphens")
	ErrInvalidFullName    = errors.New("full_name must contain 1 to 150 characters")
	ErrInvalidEmail       = errors.New("email must be a valid email address up to 150 characters")
	ErrInvalidPassword    = errors.New("password must contain at least 8 characters and at most 72 bytes")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrUserExists         = errors.New("username or email already registered")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidMenuFields  = errors.New("menu_code must contain 1 to 50 characters and menu_name must contain 1 to 100 characters")
	ErrInvalidMenuIcon    = errors.New("icon must contain at most 100 characters")
	ErrInvalidMenuPath    = errors.New("path must contain 1 to 255 characters")
	ErrMenuCodeExists     = errors.New("menu_code already exists")
	ErrParentMenuNotFound = errors.New("parent menu not found")
	ErrMenuUserNotFound   = errors.New("active user not found")
)
