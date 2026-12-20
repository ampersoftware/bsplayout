package walk

import (
	stderrors "errors"
	"math"
	"strings"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/geom"
)

func TestGrid_FloodClimbsLedgesUpToACrouchJump(t *testing.T) {
	for _, tc := range []struct {
		name   string
		height float64
		want   bool
	}{
		{"step", 18, true},
		{"jump", 45, true},
		{"highest crouch-jump", 72, true},
		{"too high", 73, false},
		{"wall", 200, false},
	} {
		ledge := box{mins: vec{X: 0, Y: -256}, maxs: vec{X: 512, Y: 256, Z: tc.height}}
		if got := reachedAt(flooded(t, vec{X: -300}, []box{ground, ledge}), vec{X: 300, Z: tc.height}); got != tc.want {
			t.Errorf("%s: up %g: reached = %v", tc.name, tc.height, got)
		}
		// The way down always works.
		if !reachedAt(flooded(t, vec{X: 300, Z: tc.height}, []box{ground, ledge}), vec{X: -300}) {
			t.Errorf("%s: down %g: not reached", tc.name, tc.height)
		}
	}
}

func TestGrid_FloodDropsAnyDistance(t *testing.T) {
	tower := box{mins: vec{X: 0, Y: -256}, maxs: vec{X: 512, Y: 256, Z: 4000}}
	if !reachedAt(flooded(t, vec{X: 300, Z: 4000}, []box{ground, tower}), vec{X: -300}) {
		t.Error("not reached")
	}
}

func TestGrid_FloodPassesGapsThatFitAPlayer(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height float64
		want          bool
	}{
		{"wide", 128, 128, true},
		{"as wide as a player", 48, 128, true},
		{"too narrow", 38, 128, false},
		{"room to crouch", 128, 64, true},
		{"too low", 128, 60, false},
	} {
		// The gap sits off the cell grid to catch rounding.
		for _, shift := range []float64{0, 1, 3, 5, 7} {
			wall := []box{
				ground,
				{mins: vec{X: 0, Y: -256}, maxs: vec{X: 32, Y: shift, Z: 300}},
				{mins: vec{X: 0, Y: shift + tc.width}, maxs: vec{X: 32, Y: 256, Z: 300}},
				{mins: vec{X: 0, Y: shift, Z: tc.height}, maxs: vec{X: 32, Y: shift + tc.width, Z: 300}},
			}
			if got := reachedAt(flooded(t, vec{X: -300}, wall), vec{X: 300}); got != tc.want {
				t.Errorf("%s: shift %g: reached = %v", tc.name, shift, got)
			}
		}
	}
}

func TestGrid_FloodWalksUpSlopesThatCanBeStoodOn(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  float64
		want bool
	}{
		{"walkable", 256, true},   // 45 degrees, normal Z 0.707
		{"too steep", 220, false}, // normal Z 0.65
		{"very steep", 64, false}, // normal Z 0.24
		{"gentle", 500, true},     // normal Z 0.89
	} {
		top := box{mins: vec{X: 0, Y: -256}, maxs: vec{X: 512, Y: 256, Z: 256}}
		g := flooded(t, vec{X: -500}, []box{{mins: vec{X: -1024, Y: -256, Z: -16}, maxs: ground.maxs}, top}, wedge{-tc.run, 0, 256})
		if got := reachedAt(g, vec{X: 300, Z: 256}); got != tc.want {
			t.Errorf("%s: reached = %v", tc.name, got)
		}
	}
}

func TestGrid_FloodKeepsLevelsApart(t *testing.T) {
	deck := box{mins: vec{X: -256, Y: -256, Z: 200}, maxs: vec{X: 256, Y: 256, Z: 216}}
	g := flooded(t, vec{X: 0}, []box{ground, deck})
	if !reachedAt(g, vec{X: 100}) || reachedAt(g, vec{X: 100, Z: 216}) {
		t.Error("from below: only the ground should be reached")
	}
	g = flooded(t, vec{X: 0, Z: 220}, []box{ground, deck})
	if !reachedAt(g, vec{X: 100}) || !reachedAt(g, vec{X: 100, Z: 216}) {
		t.Error("from above: both levels should be reached")
	}
	if n := len(g.Floors(g.CellAt(100, 0))); n != 2 {
		t.Errorf("%d floors", n)
	}
}

func TestGrid_FloodStopsAtLethalTriggers(t *testing.T) {
	// A trench with a trigger hanging well above its bottom.
	trench := []box{
		{mins: vec{X: -512, Y: -256, Z: -600}, maxs: vec{X: 512, Y: 256, Z: -500}},
		{mins: vec{X: -512, Y: -256, Z: -500}, maxs: vec{X: -128, Y: 256}},
		{mins: vec{X: -128, Y: -256, Z: -300}, maxs: vec{X: 512, Y: 256, Z: -280}, flags: geom.Lethal},
	}
	g := flooded(t, vec{X: -300}, trench)
	if reachedAt(g, vec{X: 200, Z: -500}) {
		t.Error("the floor below the trigger was reached")
	}
	if !g.LethalAt(vec{X: 200}) || g.LethalAt(vec{X: -300}) {
		t.Error("LethalAt is wrong")
	}
	if g.LethalAt(vec{X: 200, Z: -2000}) {
		t.Error("LethalAt below every floor is true")
	}
	if !reachedAt(flooded(t, vec{X: -300}, trench[:2]), vec{X: 200, Z: -500}) {
		t.Error("without the trigger the floor should be reached")
	}
}

func TestGrid_FloodDoesNotWalkOnTheSky(t *testing.T) {
	sky := box{mins: vec{X: 512, Y: -256, Z: -516}, maxs: vec{X: 2000, Y: 256, Z: -500}, flags: geom.Sky}
	if g := flooded(t, vec{}, []box{ground, sky}); reachedAt(g, vec{X: 1000, Z: -500}) {
		t.Error("the sky was reached")
	}
}

func TestGrid_FloodClimbsOutOfWater(t *testing.T) {
	bank := box{mins: vec{X: 0, Y: -256}, maxs: vec{X: 512, Y: 256, Z: 200}}
	water := box{mins: vec{X: -512, Y: -256}, maxs: vec{X: 0, Y: 256, Z: 190}, flags: geom.Water}
	if !reachedAt(flooded(t, vec{X: -300}, []box{ground, bank, water}), vec{X: 300, Z: 200}) {
		t.Error("not reached from the water")
	}
	if reachedAt(flooded(t, vec{X: -300}, []box{ground, bank}), vec{X: 300, Z: 200}) {
		t.Error("reached without water")
	}
}

func TestGrid_SeedSnapsToTheFloor(t *testing.T) {
	wall := box{mins: vec{X: 0, Y: -256}, maxs: vec{X: 64, Y: 256, Z: 300}}
	for name, seed := range map[string]vec{
		"floating":         {X: -300, Z: 100},
		"slightly below":   {X: -300, Z: -4},
		"against the wall": {X: -10, Z: 20},
	} {
		if g := flooded(t, seed, []box{ground, wall}); !reachedAt(g, vec{X: -200}) || reachedAt(g, vec{X: 200}) {
			t.Errorf("%s: wrong side reached", name)
		}
	}
	if n, err := newGrid(scene(t, []box{ground}), 8, tf2).Flood([]vec{{X: 5000}, {Z: 4000}}, tf2.Moves(), FromSpawn); n != 0 || err != nil {
		t.Errorf("%d far seeds landed, %v", n, err)
	}
}

func TestGrid_FloodKeepsTheStrongerState(t *testing.T) {
	wall := box{mins: vec{X: 0, Y: -256}, maxs: vec{X: 64, Y: 256, Z: 300}}
	g := flooded(t, vec{X: -300}, []box{ground, wall})
	if _, err := g.Flood([]vec{{X: -200}, {X: 300}}, tf2.Moves(), FromSeed); err != nil {
		t.Fatal(err)
	}
	if f := g.ReachedNear(vec{X: -200}); f == nil || f.State != FromSpawn {
		t.Errorf("spawn side = %v", f)
	}
	if f := g.ReachedNear(vec{X: 300}); f == nil || f.State != FromSeed {
		t.Errorf("seed side = %v", f)
	}
	if f := g.ReachedNear(vec{X: 5000}); f != nil {
		t.Errorf("ReachedNear(far away) = %v", f)
	}
}

func TestGrid_FloodReportsTooMuchWork(t *testing.T) {
	g := flooded(t, vec{}, []box{ground})
	g.chunks = make([]*chunk, len(g.chunks))
	g.work = maxWork
	if _, err := g.Flood([]vec{{}}, tf2.Moves(), FromSpawn); !stderrors.Is(err, ErrTooLarge) || !strings.Contains(err.Error(), "--cell") {
		t.Errorf("Flood() = %v", err)
	}
}

func TestGrid_ReportsItsFrame(t *testing.T) {
	g := newGrid(scene(t, []box{ground}), 8, tf2)
	if g.Cell() != 8 || g.MinX() != -512 || g.MinY() != -256 || g.Width() != 128 || g.Height() != 64 {
		t.Errorf("frame = %g, %g, %g, %dx%d", g.Cell(), g.MinX(), g.MinY(), g.Width(), g.Height())
	}
	if g.Half() != tf2.HalfWidth-4-slack {
		t.Errorf("Half() = %g", g.Half())
	}
	if x, y := g.Center(0, 0); x != -508 || y != -252 {
		t.Errorf("Center(0, 0) = %g, %g", x, y)
	}
	if x, y := g.CellAt(-508, -252); x != 0 || y != 0 {
		t.Errorf("CellAt() = %d, %d", x, y)
	}
	if x, y := g.CellAt(-600, 0); x >= 0 || y < 0 {
		t.Errorf("CellAt(outside) = %d, %d, want a negative x", x, y)
	}
}

func TestGrid_FillsOnlyWhereTheFloodGoesUntilLoadAll(t *testing.T) {
	wide := box{mins: vec{X: -2048, Y: -256, Z: -16}, maxs: vec{X: 2048, Y: 256}}
	g := newGrid(scene(t, []box{wide, {mins: vec{X: -1, Y: -256}, maxs: vec{X: 1, Y: 256, Z: 300}}}), 8, tf2)
	if a := g.Filled(); !a.Empty() || g.Floors(0, 0) != nil || g.FloorCount() != 0 {
		t.Errorf("a new grid is filled: %+v", a)
	}
	if _, err := g.Flood([]vec{{X: -1500}}, tf2.Moves(), FromSpawn); err != nil {
		t.Fatal(err)
	}
	filled := g.Filled()
	if filled.X1 >= g.Width()-1 {
		t.Errorf("Filled() = %+v, want the far side left empty", filled)
	}
	reached := g.Reached()
	if reached.Empty() || reached.X1 > filled.X1 {
		t.Errorf("Reached() = %+v within %+v", reached, filled)
	}
	if err := g.LoadAll(); err != nil {
		t.Fatal(err)
	}
	if all := g.Filled(); all.X0 != 0 || all.X1 != g.Width()-1 || g.FloorCount() < g.Width()*g.Height() {
		t.Errorf("after LoadAll Filled() = %+v, %d floors", all, g.FloorCount())
	}
	if g.Floors(-1, 0) != nil || g.Floors(g.Width(), 0) != nil {
		t.Error("Floors() outside the grid is not empty")
	}
}

func TestGrid_AppendFloorsMergesTouchingSolidsAndLeavesHeadroom(t *testing.T) {
	g := newGrid(scene(t, []box{ground}), 8, tf2)
	floors := g.appendFloors(nil, []geom.Span{
		{Lo: -16, Hi: 0, NZ: 1},
		{Lo: -0.01, Hi: 10, NZ: 0.5}, // a ramp on top of the ground
		{Lo: 100, Hi: 120, NZ: 1, Flags: geom.Sky},
		{Lo: 5, Hi: 60, Flags: geom.Water},
		{Lo: 300, Hi: 400, Flags: geom.Lethal},
	})
	if len(floors) != 2 {
		t.Fatalf("appendFloors() = %+v", floors)
	}
	low, high := floors[0], floors[1]
	if low.Z != 10 || low.Ceil != float32(100-tf2.DuckHeight) || low.NZ != 0.5 || low.WaterZ != 60 {
		t.Errorf("low floor = %+v", low)
	}
	// The high floor is the sky, which kills whoever lands on it.
	if high.Z != 120 || !math.IsInf(float64(high.Ceil), 1) || !high.Lethal(tf2) || !math.IsInf(float64(high.WaterZ), -1) {
		t.Errorf("high floor = %+v", high)
	}
}

func TestGrid_FloodFitsTheGoldSrcPlayerThroughSmallerGaps(t *testing.T) {
	gold := GoldSrcPlayer()
	for _, tc := range []struct {
		name          string
		width, height float64
		want          bool
	}{
		{"as wide as a player", 32, 128, true},
		{"too narrow", 28, 128, false},
		{"room to crouch", 128, 37, true},
		{"too low", 128, 34, false},
	} {
		wall := []box{
			ground,
			{mins: vec{X: 0, Y: -256}, maxs: vec{X: 32, Y: 3, Z: 300}},
			{mins: vec{X: 0, Y: 3 + tc.width}, maxs: vec{X: 32, Y: 256, Z: 300}},
			{mins: vec{X: 0, Y: 3, Z: tc.height}, maxs: vec{X: 32, Y: 3 + tc.width, Z: 300}},
		}
		if got := reachedAt(floodedAs(t, gold, vec{X: -300}, wall), vec{X: 300}); got != tc.want {
			t.Errorf("%s: reached = %v", tc.name, got)
		}
	}
	for height, want := range map[float64]bool{63: true, 64: false} {
		ledge := box{mins: vec{X: 0, Y: -256}, maxs: vec{X: 512, Y: 256, Z: height}}
		if got := reachedAt(floodedAs(t, gold, vec{X: -300}, []box{ground, ledge}), vec{X: 300, Z: height}); got != want {
			t.Errorf("ledge %g: reached = %v", height, got)
		}
	}
}
