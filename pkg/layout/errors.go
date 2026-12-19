package layout

import "errors"

var (
	// ErrNoSeeds is returned when nothing to flood from stands on a floor.
	ErrNoSeeds = errors.New("no spawn, objective or pickup stands on walkable floor")
	// ErrInvalidConfig is returned for settings out of range.
	ErrInvalidConfig = errors.New("invalid config")
)
