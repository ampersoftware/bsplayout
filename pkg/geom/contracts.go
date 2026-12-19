// Package geom turns a parsed map into collision solids and answers one question
// about them: which heights are blocked in a vertical column, for a point or for
// a box of a given half width.
//
// Blocking a box is computed as blocking a point against solids grown by the
// box, which is how the engine sweeps player hulls: every brush plane moves out
// by the box's extent along its normal. Compiled brushes carry the bevel planes
// that make this exact.
package geom

import (
	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/models"
)

const (
	// Invisible solids block players but have nothing to look at: player
	// clips, sky and other tool textures.
	Invisible Flags = 1 << iota
	// Water can be swum through. It does not block.
	Water
	// Lethal volumes kill players that enter them. They do not block.
	Lethal
	// Sky solids have a sky texture on top. They block like any other, but
	// what lands on them has left the map.
	Sky
)

// Flags describe a solid.
type Flags uint8

// Scene holds solids and finds those near a column. Index must be called after
// adding solids and before any Column or Density call.
type Scene interface {
	// AddBrush adds a convex solid given by outward planes. origin and angles
	// place brush models. Solids that enclose nothing are dropped.
	AddBrush(planes []bsp.Plane, origin, angles bsp.Vec3, flags Flags)
	// AddHull adds the convex solid around the points of a hull and returns
	// how many planes that took.
	AddHull(h models.Hull, origin, angles bsp.Vec3, flags Flags) int
	// AddTriangle adds a surface without thickness.
	AddTriangle(a, b, c bsp.Vec3, flags Flags)
	// Bounds returns the extent of everything that blocks.
	Bounds() (mins, maxs bsp.Vec3)
	// Index prepares the scene for Column calls with half widths up to reach.
	Index(reach float64) error
	// Density returns the highest number of solids a Column call looks at
	// inside a square with the given corner.
	Density(x, y, size float64) int
	// Column appends every solid that covers the column at x, y to buf,
	// unsorted. Spans say where the box's base would have to be to touch the
	// solid, for a box with no height; callers lower Lo by the height they need.
	Column(buf []Span, x, y, half float64) []Span
}
