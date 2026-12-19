// Package walk finds where a player can stand and which of those places can be
// reached.
//
// Heights are those of a player's feet, with the player's box centred on the
// cell. A floor is the top of something that blocks the box, so clearance from
// walls and headroom are part of the grid and need no separate test.
package walk

import "github.com/ampersoftware/bsplayout/pkg/bsp"

// Player dimensions: g_TFViewVectors in game/shared/tf/tf_gamerules.cpp.
const (
	HullHalfWidth = 24.0
	StandHeight   = 82.0
	DuckHeight    = 62.0

	// MaxStandZ is the steepest ground normal a player can stand on, from
	// CGameMovement::CategorizePosition in game/shared/gamemovement.cpp.
	MaxStandZ = 0.7
)

const (
	// Unreached floors cannot be walked to.
	Unreached State = iota
	// FromSeed floors were only reached from a control point, flag or pickup.
	FromSeed
	// FromSpawn floors can be walked to from a team spawn.
	FromSpawn
)

// State says how a floor was reached. A larger state is a stronger one.
type State uint8

// Grid is a multi-level height map. It is filled where flood fill goes, as most
// of a map's bounding box is skybox and empty space. Its methods must not be
// called concurrently with Flood, Seed, LethalAt, ReachedNear or LoadAll, which
// fill it.
type Grid interface {
	// Cell returns the width of a cell in units.
	Cell() float64
	// MinX and MinY return the world position of the corner of cell 0, 0.
	MinX() float64
	MinY() float64
	// Width and Height return the size of the grid in cells.
	Width() int
	Height() int
	// Half returns the half width used for the player box. It is smaller than
	// the real one by half a cell, so that a gap a player just fits through
	// always contains a cell centre.
	Half() float64
	// Center returns the world position of a cell's middle.
	Center(x, y int) (wx, wy float64)
	// CellAt returns the cell that contains a world position. It may be outside.
	CellAt(wx, wy float64) (x, y int)
	// Floors returns the floors of a cell, lowest first. It is empty outside
	// the part of the grid that has been filled.
	Floors(x, y int) []Floor
	// FloorCount returns the number of floors in the filled part of the grid.
	FloorCount() int
	// Filled returns the part of the grid that has been filled.
	Filled() Area
	// Reached returns the part of the grid with reached floors.
	Reached() Area
	// LoadAll fills the whole grid, for debugging.
	LoadAll() error
	// Seed finds the floor a player placed at a world position would land on.
	// It prefers the nearest cell and, within it, the highest floor not above
	// the point.
	Seed(p bsp.Vec3) (x, y, floor int, ok bool)
	// ReachedNear returns the reached floor that belongs to a world position,
	// or nil.
	ReachedNear(p bsp.Vec3) *Floor
	// LethalAt reports whether a fall from a world position ends in a lethal
	// trigger.
	LethalAt(p bsp.Vec3) bool
	// Flood marks everything reachable from the seeds with state. Floors that
	// already have a stronger state keep it. It returns how many seeds landed
	// on a floor.
	Flood(seeds []bsp.Vec3, moves Moves, state State) (int, error)
}
