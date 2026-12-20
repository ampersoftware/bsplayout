package walk

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestNewGrid_CoversTheScene(t *testing.T) {
	g := NewGrid(scene(t, []box{ground}), 16, tf2)
	if g.Width() != 64 || g.Height() != 32 || g.Cell() != 16 || g.Player() != tf2 {
		t.Errorf("NewGrid() = %dx%d of %g for %+v", g.Width(), g.Height(), g.Cell(), g.Player())
	}
}

func TestTF2Player_IsTheTeamFortressBox(t *testing.T) {
	if p := TF2Player(); p.HalfWidth != 24 || p.StandHeight != 82 || p.DuckHeight != 62 || p.Jump != 72 {
		t.Errorf("TF2Player() = %+v", p)
	}
}

func TestGoldSrcPlayer_IsTheHalfLifeBox(t *testing.T) {
	if p := GoldSrcPlayer(); p.HalfWidth != 16 || p.StandHeight != 72 || p.DuckHeight != 36 || p.Jump != 63 {
		t.Errorf("GoldSrcPlayer() = %+v", p)
	}
}

func TestPlayerFor_PicksThePlayerOfTheEngine(t *testing.T) {
	if PlayerFor(bsp.Source) != TF2Player() || PlayerFor(bsp.GoldSrc) != GoldSrcPlayer() {
		t.Errorf("PlayerFor() = %+v, %+v", PlayerFor(bsp.Source), PlayerFor(bsp.GoldSrc))
	}
}
