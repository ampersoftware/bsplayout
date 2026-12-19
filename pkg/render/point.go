package render

import "math"

func newPoint(x, y float64) point {
	return point{x: x, y: y}
}

// point is a position in image space.
type point struct{ x, y float64 }

// distance returns how far p is from the segment a-b.
func (p point) distance(a, b point) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = min(1, max(0, ((p.x-a.x)*dx+(p.y-a.y)*dy)/l))
	}

	return math.Hypot(p.x-a.x-t*dx, p.y-a.y-t*dy)
}
