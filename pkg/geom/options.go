package geom

import "github.com/ampersoftware/bsplayout/pkg/models"

// Options adjusts which brush entities block.
type Options struct {
	// Ignore and Include match an entity's classname or targetname.
	Ignore, Include []string
	// Models finds the collision of props. Without it they do not block.
	Models models.Library
}
