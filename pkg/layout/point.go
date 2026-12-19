package layout

import "github.com/ampersoftware/bsplayout/pkg/bsp"

// newPoint converts a position, rounded to a thousandth of a unit.
func newPoint(v bsp.Vec3) Point {
	return Point{X: coordinate(v.X).rounded(), Y: coordinate(v.Y).rounded(), Z: coordinate(v.Z).rounded()}
}

// Point is a world position.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}
