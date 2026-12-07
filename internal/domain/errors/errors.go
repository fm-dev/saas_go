package errors

import "errors"

var (
	ErrNotFound     = errors.New("task not found")
	ErrInvalidTitle = errors.New("title must contain 1 to 200 characters")
)
