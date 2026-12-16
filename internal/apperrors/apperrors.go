package apperrors

import "errors"

var (
	ErrNotFound         = errors.New("Todo not found")
	ErrNothingUpdate    = errors.New("Nothing to update")
	ErrTitleEmpty       = errors.New("Title must not be empty")
	ErrDescriptionEmpty = errors.New("Description must not be empty")
	ErrInvalidId        = errors.New("Invalid ID")
)
