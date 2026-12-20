package geom

import (
	"math"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// windingEpsilon is how close to a plane a point counts as lying on it, as
// ON_EPSILON in the GoldSrc compilers.
const windingEpsilon = 0.01

// newWinding returns a square on a plane, size units from its middle to each
// side. Seen from the front, the corners go clockwise, as in BaseWindingForPlane
// of the GoldSrc compilers, so that every face of a solid turns the same way.
func newWinding(p bsp.Plane, size float64) winding {
	up := bsp.Vec3{Z: 1}
	if math.Abs(p.Normal.Z) > math.Max(math.Abs(p.Normal.X), math.Abs(p.Normal.Y)) {
		up = bsp.Vec3{X: 1}
	}
	up = up.Sub(p.Normal.Scale(up.Dot(p.Normal)))
	up = up.Scale(size / up.Len())
	right := up.Cross(p.Normal)
	middle := p.Normal.Scale(p.Dist)

	return winding{
		middle.Sub(right).Add(up), middle.Add(right).Add(up),
		middle.Add(right).Sub(up), middle.Sub(right).Sub(up),
	}
}

// winding is a convex polygon.
type winding []bsp.Vec3

// clip returns the part of the winding behind a plane, where n·x <= dist, or
// nil when nothing is left. Points within windingEpsilon of the plane stay.
func (w winding) clip(p bsp.Plane) winding {
	dists := make([]float64, len(w))
	front, back := false, false
	for i, v := range w {
		dists[i] = p.Normal.Dot(v) - p.Dist
		front = front || dists[i] > windingEpsilon
		back = back || dists[i] < -windingEpsilon
	}
	switch {
	case !front:
		return w
	case !back:
		return nil
	}

	out := make(winding, 0, len(w)+1)
	for i, v := range w {
		d := dists[i]
		if d <= windingEpsilon {
			out = append(out, v)
		}
		next := dists[(i+1)%len(w)]
		if (d > windingEpsilon && next < -windingEpsilon) || (d < -windingEpsilon && next > windingEpsilon) {
			t := d / (d - next)
			out = append(out, v.Add(w[(i+1)%len(w)].Sub(v).Scale(t)))
		}
	}
	if len(out) < 3 {
		return nil
	}

	return out
}
