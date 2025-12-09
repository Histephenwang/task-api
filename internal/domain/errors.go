package domain

import "errors"

var (
	ErrTaskNotFound  = errors.New("task not found")
	ErrTaskConflict  = errors.New("task already exists")
	ErrInvalidStatus = errors.New("invalid task status")
	ErrInternal      = errors.New("internal error")
)
