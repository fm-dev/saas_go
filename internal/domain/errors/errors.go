package errors

import "errors"

var (
	ErrNotFound        = errors.New("task not found")
	ErrInvalidTitle    = errors.New("title must contain 1 to 200 characters")
	ErrInvalidUsername = errors.New("username must contain 3 to 50 letters, digits, underscores, dots, or hyphens")
	ErrInvalidFullName = errors.New("full_name must contain 1 to 150 characters")
	ErrInvalidEmail    = errors.New("email must be a valid email address up to 150 characters")
	ErrInvalidPassword = errors.New("password must contain at least 8 characters and at most 72 bytes")
	ErrUserExists      = errors.New("username or email already registered")
)
