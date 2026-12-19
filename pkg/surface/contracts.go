// Package surface turns reachable player positions into the floors to draw.
//
// The walk grid knows where the middle of a player can be. The floor a player
// sees extends further, right up to the walls, and may lie below an invisible
// clip ramp. This package samples the real geometry at image resolution, keeps
// the surfaces under reachable positions and says what bounds them.
//
// Every level of every pixel is kept, so an image per floor can be made from a
// Map without going back to the geometry.
package surface

// StepHeight is sv_stepsize from game/shared/movevars_shared.cpp: what a
// player walks over without jumping.
const StepHeight = 18.0

const (
	// Open means the floor continues.
	Open Edge = iota
	// Wall is a visible obstacle.
	Wall
	// Drop is a ledge, or an end without anything visible, such as a player clip.
	Drop
)

// Edge says what lies on one side of a level.
type Edge uint8

// The sides of a pixel.
const (
	Right Side = iota
	Down
	Left
	Up
)

// Side indexes Level.Edges, in image directions.
type Side int

// Offsets holds the pixel step of every Side.
var Offsets = [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

// Map is the set of floors in image space: pixel 0,0 is the north-west corner.
// It is read only, so it may be used from many goroutines.
type Map interface {
	// Unit returns the size of a pixel in world units.
	Unit() float64
	// MinX and MaxY return the world position of the image's top left corner.
	MinX() float64
	MaxY() float64
	// Width and Height return the size of the image in pixels.
	Width() int
	Height() int
	// Center returns the world position of a pixel's middle.
	Center(x, y int) (wx, wy float64)
	// ToPixel returns the image position of a world position. Whole numbers are
	// pixel corners, so the middle of the first pixel is 0.5, 0.5.
	ToPixel(wx, wy float64) (px, py float64)
	// Levels returns the floors of a pixel, lowest first. Outside the image it
	// is empty.
	Levels(x, y int) []Level
	// Top returns the highest floor of a pixel, or nil.
	Top(x, y int) *Level
	// Near returns the floor of a pixel within a step of z, or nil.
	Near(x, y int, z float32) *Level
}
