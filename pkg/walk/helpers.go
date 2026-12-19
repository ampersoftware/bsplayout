package walk

import "github.com/ampersoftware/bsplayout/pkg/geom"

// NewGrid lays an empty grid with cells of the given width over the scene,
// which must be indexed for at least HullHalfWidth.
func NewGrid(scene geom.Scene, cell float64) Grid {
	return newGrid(scene, cell)
}

// DefaultMoves returns TF2's movement: a 289 u/s jump against 800 gravity rises
// 52 units, and ducking lifts the feet by another 20 (tf_gamemovement.cpp).
func DefaultMoves() Moves { return newMoves(72) }
