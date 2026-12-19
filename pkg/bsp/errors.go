package bsp

import "errors"

var (
	// ErrNotBSP is returned for a file that is not a Source engine map.
	ErrNotBSP = errors.New("bsp: not a Source engine BSP file")
	// ErrUnsupported is returned for a map of a BSP version or lump version
	// this package does not read.
	ErrUnsupported = errors.New("bsp: unsupported map")
	// ErrMalformed is returned for a map whose structure is corrupt or that
	// describes more work than the limits allow.
	ErrMalformed = errors.New("bsp: malformed map")
)
