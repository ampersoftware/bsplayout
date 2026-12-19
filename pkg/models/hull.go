package models

import "github.com/ampersoftware/bsplayout/pkg/bsp"

func newHull() Hull {
	return Hull{}
}

// Hull is a convex solid.
type Hull struct {
	Points []bsp.Vec3
	// Triangles are the faces, as indexes into Points, all wound the same way.
	Triangles [][3]int
}

// BoxHull returns the hull of an axis-aligned box. Corner i is at the maximum
// of X, Y and Z for bits 0, 1 and 2. It has no triangles, as the axial planes
// that every hull gets are all a box needs.
func BoxHull(mins, maxs bsp.Vec3) Hull {
	h := newHull()
	for i := range 8 {
		p := mins
		if i&1 != 0 {
			p.X = maxs.X
		}
		if i&2 != 0 {
			p.Y = maxs.Y
		}
		if i&4 != 0 {
			p.Z = maxs.Z
		}
		h.Points = append(h.Points, p)
	}

	return h
}

// Bounds returns the smallest box around the points.
func (h Hull) Bounds() (mins, maxs bsp.Vec3) {
	if len(h.Points) == 0 {
		return bsp.Vec3{}, bsp.Vec3{}
	}
	mins, maxs = h.Points[0], h.Points[0]
	for _, p := range h.Points {
		mins, maxs = mins.Min(p), maxs.Max(p)
	}

	return mins, maxs
}
