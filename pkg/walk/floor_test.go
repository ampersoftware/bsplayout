package walk

import (
	"math"
	"testing"
)

func TestFloor_ReachedNeedsAStateAndFooting(t *testing.T) {
	f := newFloor(0, math.Inf(1), 1, false)
	if f.Reached() {
		t.Error("an unreached floor is reached")
	}
	f.State = FromSeed
	if !f.Reached() || !f.Standable() {
		t.Error("a reached level floor is not reached")
	}
	f.NZ = 0.5
	if f.Reached() || f.Standable() {
		t.Error("a steep floor is reached")
	}
}

func TestFloor_CanStandNeedsTheHeadroomOfAStandingPlayer(t *testing.T) {
	if f := newFloor(0, tf2.StandHeight-tf2.DuckHeight, 1, false); !f.CanStand(tf2) {
		t.Error("exactly enough headroom is not enough")
	}
	if f := newFloor(0, 10, 1, false); f.CanStand(tf2) {
		t.Error("a crawlspace allows standing")
	}
}

func TestFloor_TheSkyKillsAndLethalVolumesKillFromAbove(t *testing.T) {
	sky := newFloor(0, math.Inf(1), 1, true)
	if !sky.Lethal(tf2) || sky.survives(0, float32(tf2.DuckHeight)) {
		t.Error("the sky is not lethal")
	}
	f := newFloor(0, math.Inf(1), 1, false)
	f.deadly = 100
	if !f.survives(50, float32(tf2.DuckHeight)) || f.survives(150, float32(tf2.DuckHeight)) || f.Lethal(tf2) {
		t.Error("a trigger high above is wrong")
	}
	f.deadly = 10
	if !f.Lethal(tf2) {
		t.Error("a trigger at the feet is not lethal")
	}
}

func TestFloor_LeadsToNeedsRoomOnBothSides(t *testing.T) {
	from := newFloor(0, 100, 1, false)
	from.budget = 72
	for _, tc := range []struct {
		z, ceil float64
		want    bool
	}{
		{0, 100, true}, {72, 200, true}, {73, 200, false}, {-500, -400, false}, {-500, 50, true},
	} {
		to := newFloor(tc.z, tc.ceil, 1, false)
		if got := from.leadsTo(&to); got != tc.want {
			t.Errorf("leadsTo(z %g, ceil %g) = %t, want %t", tc.z, tc.ceil, got, tc.want)
		}
	}
}

func TestFloor_RiseRefreshesOnFirmGroundAndInWater(t *testing.T) {
	moves := tf2.Moves()
	f := newFloor(10, math.Inf(1), 1, false)
	if got := f.rise(0, moves); got != 82 {
		t.Errorf("rise() on level ground = %g", got)
	}
	steep := newFloor(10, math.Inf(1), 0.5, false)
	if got := steep.rise(40, moves); got != 40 {
		t.Errorf("rise() on a slope = %g, want what it arrived with", got)
	}
	steep.WaterZ = 100
	if got := steep.rise(40, moves); got != 100+waterExit {
		t.Errorf("rise() in water = %g", got)
	}
}

func TestFloor_CoveredWhenSomethingIsInTheWay(t *testing.T) {
	f := newFloor(0, 10, 1, false)
	if f.covered(10+tf2.DuckHeight, tf2.DuckHeight) || !f.covered(11+tf2.DuckHeight, tf2.DuckHeight) {
		t.Error("covered(, tf2.DuckHeight) is wrong")
	}
}
