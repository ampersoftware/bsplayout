package geom

import (
	"math"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// newTriangle builds a triangle, or reports false when it has no area.
func newTriangle(a, b, c bsp.Vec3, flags Flags) (triangle, bool) {
	n := b.Sub(a).Cross(c.Sub(a))
	length := n.Len()
	if length < 1e-6 {
		return triangle{}, false
	}

	t := triangle{v: [3]bsp.Vec3{a, b, c}, flags: flags, nz: math.Abs(n.Z) / length}
	t.mins = a.Min(b).Min(c)
	t.maxs = a.Max(b).Max(c)
	if t.nz > 0.01 {
		t.flat, t.slopeX, t.slopeY = true, -n.X/n.Z, -n.Y/n.Z
	}

	return t, true
}

// triangle is one face of a surface without thickness, such as a displacement.
type triangle struct {
	v          [3]bsp.Vec3
	mins, maxs bsp.Vec3
	// slopeX and slopeY are dz/dx and dz/dy. They are unset for steep walls,
	// where flat is false.
	slopeX, slopeY float64
	flat           bool
	nz             float64
	flags          Flags
}

// column returns the height range of the part of the triangle inside the box.
func (t *triangle) column(x, y, half float64) (lo, hi float64, ok bool) {
	if x < t.mins.X-half || x > t.maxs.X+half || y < t.mins.Y-half || y > t.maxs.Y+half {
		return 0, 0, false
	}

	if t.flat {
		inside := true
		sign := 1.0
		if t.area() < 0 {
			sign = -1
		}
		for i := range 3 {
			a, b := t.v[i], t.v[(i+1)%3]
			ex, ey := (b.X-a.X)*sign, (b.Y-a.Y)*sign
			d := ex*(y-a.Y) - ey*(x-a.X)
			reach := half*(math.Abs(ex)+math.Abs(ey)) + 1e-6
			if d < -reach {
				return 0, 0, false
			}
			inside = inside && d >= reach
		}
		// A point, or a box that does not cross an edge, needs no clipping.
		if inside || half == 0 {
			z := t.v[0].Z + t.slopeX*(x-t.v[0].X) + t.slopeY*(y-t.v[0].Y)
			spread := half * (math.Abs(t.slopeX) + math.Abs(t.slopeY))

			return max(z-spread, t.mins.Z), min(z+spread, t.maxs.Z), true
		}
	} else if half == 0 {
		return 0, 0, false
	}

	return t.clip(x, y, half)
}

// area returns twice the signed area seen from above.
func (t *triangle) area() float64 {
	a, b, c := t.v[0], t.v[1], t.v[2]

	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

// clip cuts the triangle to the box and returns the height range that is left.
func (t *triangle) clip(x, y, half float64) (lo, hi float64, ok bool) {
	// Each of the four cuts adds at most one corner.
	var buf [2][8]bsp.Vec3
	poly := append(buf[0][:0], t.v[:]...)
	for side := range 4 {
		next := buf[1-side%2][:0]
		for i, a := range poly {
			b := poly[(i+1)%len(poly)]
			var da, db float64
			switch side {
			case 0:
				da, db = a.X-(x-half), b.X-(x-half)
			case 1:
				da, db = (x+half)-a.X, (x+half)-b.X
			case 2:
				da, db = a.Y-(y-half), b.Y-(y-half)
			default:
				da, db = (y+half)-a.Y, (y+half)-b.Y
			}
			if da >= 0 {
				next = append(next, a)
			}
			if (da > 0 && db < 0) || (da < 0 && db > 0) {
				next = append(next, a.Add(b.Sub(a).Scale(da/(da-db))))
			}
		}
		if len(next) == 0 {
			return 0, 0, false
		}
		poly = next
	}

	lo, hi = math.Inf(1), math.Inf(-1)
	for _, p := range poly {
		lo, hi = min(lo, p.Z), max(hi, p.Z)
	}

	return lo, hi, true
}
