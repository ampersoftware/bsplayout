package walk

import "errors"

// ErrTooLarge is returned when filling the grid would go over its limits.
var ErrTooLarge = errors.New("walk: the playable area is too large or too detailed")
