package usecases

import "errors"

var ErrNotFound = errors.New("item not found")

type ValidationError string

const ErrItemIDMismatch = ValidationError("item ID must match the target ID")

func (err ValidationError) Error() string {
	return string(err)
}
