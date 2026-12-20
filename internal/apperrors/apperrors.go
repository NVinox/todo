package apperrors

import "errors"

var (
	ErrNotFound      = errors.New("Todo not found")
	ErrNothingUpdate = errors.New("Nothing to update")
	ErrInvalidId     = errors.New("Invalid ID")
)
