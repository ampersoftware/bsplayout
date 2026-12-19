package models

import "errors"

var (
	// ErrMalformed is returned for a model, physics mesh or archive whose
	// structure is corrupt.
	ErrMalformed = errors.New("models: malformed file")
	// ErrTooLarge is returned for a file or a set of models beyond the limits.
	ErrTooLarge = errors.New("models: too large")
)
