package geom

import "errors"

var (
	// ErrEmpty is returned for a map without anything solid.
	ErrEmpty = errors.New("geom: map has no solid geometry")
	// ErrTooDetailed is returned for geometry beyond the limits on work.
	ErrTooDetailed = errors.New("geom: map geometry is too detailed")
)
