package geom

import (
	"math"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// verticalEpsilon is the Z of a normal below which a plane counts as vertical.
const verticalEpsilon = 1e-4

func newBrush(flags Flags, mins, maxs bsp.Vec3) brush {
	return brush{flags: flags, mins: mins, maxs: maxs}
}

// brush is a convex solid.
type brush struct {
	planes     []plane
	mins, maxs bsp.Vec3
	flags      Flags
}

// encloses reports whether the brush has a volume.
func (b *brush) encloses() bool {
	return len(b.planes) >= 4 && b.mins.X < b.maxs.X && b.mins.Y < b.maxs.Y && b.mins.Z < b.maxs.Z
}

// column returns the heights the brush covers above a point, for a box of the
// given half width, and the upward normal of the surface on top.
func (b *brush) column(x, y, half float64) (lo, hi, nz float64, ok bool) {
	if x < b.mins.X-half || x > b.maxs.X+half || y < b.mins.Y-half || y > b.maxs.Y+half {
		return 0, 0, 0, false
	}

	lo, hi = math.Inf(-1), math.Inf(1)
	for i := range b.planes {
		p := &b.planes[i]
		d := p.dist + half*p.spread - p.x*x - p.y*y
		switch {
		case p.z > verticalEpsilon:
			if z := d / p.z; z < hi {
				hi, nz = z, p.z
			}
		case p.z < -verticalEpsilon:
			lo = max(lo, d/p.z)
		case d < 0:
			return 0, 0, 0, false
		}
		if lo >= hi {
			return 0, 0, 0, false
		}
	}

	return lo, hi, nz, !math.IsInf(lo, 0) && !math.IsInf(hi, 0)
}
