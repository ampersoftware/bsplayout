package walk

import (
	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/geom"
)

// NewGrid lays an empty grid with cells of the given width over the scene,
// which must be indexed for at least the player's half width.
func NewGrid(scene geom.Scene, cell float64, player Player) Grid {
	return newGrid(scene, cell, player)
}

// TF2Player returns the player of Team Fortress 2.
func TF2Player() Player {
	return Player{HalfWidth: tf2HalfWidth, StandHeight: tf2StandHeight, DuckHeight: tf2DuckHeight, Jump: tf2Jump}
}

// GoldSrcPlayer returns the player of Half-Life and Counter-Strike 1.6.
func GoldSrcPlayer() Player {
	return Player{HalfWidth: goldSrcHalfWidth, StandHeight: goldSrcStandHeight, DuckHeight: goldSrcDuckHeight, Jump: goldSrcJump}
}

// PlayerFor returns the player of the engine a map was made for.
func PlayerFor(engine bsp.Engine) Player {
	if engine == bsp.GoldSrc {
		return GoldSrcPlayer()
	}

	return TF2Player()
}
