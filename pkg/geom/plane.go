package geom

import (
	"math"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func newPlane(n bsp.Vec3, dist float64) plane {
	return plane{x: n.X, y: n.Y, z: n.Z, dist: dist, spread: math.Abs(n.X) + math.Abs(n.Y)}
}

// plane is a brush plane with the sum of its horizontal components, which is how
// far a unit-wide box pushes it out.
type plane struct {
	x, y, z, dist, spread float64
}
