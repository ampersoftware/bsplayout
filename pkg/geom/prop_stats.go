package geom

import "github.com/ampersoftware/bsplayout/pkg/bsp"

// PropStats counts the props that block players.
type PropStats struct {
	Static, Dynamic, Hulls int
	// Missing holds the positions of solid props whose model was not found.
	Missing []bsp.Vec3
	// Damaged lists the models that could not be read.
	Damaged []string
	// Moving counts solid prop_dynamic entities that do not stay as they are.
	Moving int
}
