package walk

// Player box and jump of Team Fortress 2: g_TFViewVectors in
// game/shared/tf/tf_gamerules.cpp. A 289 u/s jump against 800 gravity rises 52
// units, and ducking lifts the feet by another 20 (tf_gamemovement.cpp).
const (
	tf2HalfWidth   = 24.0
	tf2StandHeight = 82.0
	tf2DuckHeight  = 62.0
	tf2Jump        = 72.0
)

// Player box and jump of GoldSrc: VEC_HULL_MIN, VEC_HULL_MAX and
// VEC_DUCK_HULL_MIN, VEC_DUCK_HULL_MAX in pm_shared/pm_shared.c of the
// Half-Life SDK. PM_Jump launches at sqrt(2 * 800 * 45), which rises 45 units,
// and ducking in the air (PM_Duck) lifts the feet by the 18 units the hull
// shrinks at each end.
const (
	goldSrcHalfWidth   = 16.0
	goldSrcStandHeight = 72.0
	goldSrcDuckHeight  = 36.0
	goldSrcJump        = 63.0
)

// Player is the box of a player, standing and ducked, and how high they get.
type Player struct {
	// HalfWidth is half the width of the box.
	HalfWidth float64
	// StandHeight and DuckHeight are the heights of the box.
	StandHeight, DuckHeight float64
	// Jump is the highest ledge a crouch-jump reaches. It covers steps too.
	Jump float64
}

// Moves returns how far up the player gets from one floor to the next.
func (p Player) Moves() Moves { return newMoves(p.Jump) }
