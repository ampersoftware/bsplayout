package walk

import "math"

// waterExit is how far above the surface a swimmer's feet can get. They hang
// about 41 units below it (waist deep) and CheckWaterJump in
// game/shared/gamemovement.cpp climbs ledges up to 8 units above eye level,
// which is 72 above the feet.
const waterExit = 36

func newFloor(z, ceil, nz float64, sky bool) Floor {
	f := Floor{Z: float32(z), Ceil: float32(ceil), NZ: float32(nz), deadly: float32(math.Inf(1))}
	if sky {
		f.deadly = float32(math.Inf(-1))
	}

	return f
}

// Floor is one place in a cell where a player's feet can rest.
type Floor struct {
	// Z is the height of the feet and Ceil the highest they can rise before a
	// ducked player's head hits something.
	Z, Ceil float32
	// WaterZ is the surface of the water the floor lies under, or -Inf.
	WaterZ float32
	// budget is the highest the feet can get on the way through this floor.
	budget float32
	// deadly is the lowest point of the lethal volumes above the floor, +Inf
	// without any and -Inf on the sky below the map. Whoever comes from higher
	// up dies on the way down.
	deadly float32
	NZ     float32
	State  State
}

// Standable reports whether a player keeps their footing here.
func (f *Floor) Standable() bool { return f.NZ >= MaxStandZ }

// CanStand reports whether there is headroom for the player to stand up.
func (f *Floor) CanStand(p Player) bool { return f.Ceil-f.Z >= float32(p.StandHeight-p.DuckHeight) }

// Reached reports whether the floor is part of the playable area.
func (f *Floor) Reached() bool { return f.State != Unreached && f.Standable() }

// Lethal reports whether standing here kills the player.
func (f *Floor) Lethal(p Player) bool { return f.deadly < f.Z+float32(p.DuckHeight) }

// survives reports whether a player of the given ducked height whose feet
// start at z gets down here alive.
func (f *Floor) survives(z, duck float32) bool { return f.deadly >= max(z, f.Z+duck) }

// covered reports whether something solid lies between the floor and a height,
// for a player of the given ducked height.
func (f *Floor) covered(z, duck float64) bool { return z > float64(f.Ceil)+duck }

// leadsTo reports whether a player can move sideways from f into to: there must
// be a height, within reach, where the body fits on both sides. Landing on the
// other side may be a drop of any depth.
func (f *Floor) leadsTo(to *Floor) bool {
	return max(f.Z, to.Z) <= min(f.budget, f.Ceil, to.Ceil)
}

// rise returns the highest the feet can get from this floor when arriving with
// the given height budget. Ground that can be stood on refreshes it. Steep ground
// does not, so a jump onto a slope continues only as high as it started out.
func (f *Floor) rise(arriving float32, moves Moves) float32 {
	if f.Standable() {
		arriving = f.Z + float32(moves.Jump)
	}
	if f.WaterZ > f.Z {
		arriving = max(arriving, f.WaterZ+waterExit)
	}

	return arriving
}
