package handler

import (
	"errors"
	"fmt"
)

// ErrInvalidUser marks user input errors so callers can classify them with errors.Is.
var ErrInvalidUser = errors.New("invalid user")

// ValidationError represents invalid user input for a specific field.
type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for %q: %s", e.Field, e.Msg)
}

// Unwrap allows errors.Is(err, ErrInvalidUser) to match ValidationError values.
func (e *ValidationError) Unwrap() error {
	return ErrInvalidUser
}
