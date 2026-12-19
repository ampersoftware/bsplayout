package surface

import "errors"

var (
	// ErrNothingReached is returned when the grid has no reached floor.
	ErrNothingReached = errors.New("no reachable floor found")
	// ErrTooLarge is returned when the image would have too many pixels.
	ErrTooLarge = errors.New("the image is too large")
)
