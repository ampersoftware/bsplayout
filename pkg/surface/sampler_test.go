package surface

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/geom"
)

func TestSampler_FloorReachesUpToTheWalls(t *testing.T) {
	m := build(t, vec{}, room...)
	for _, p := range [][2]float64{{0, 0}, {250, 0}, {-250, 250}} {
		if l := at(m, p[0], p[1]); len(l) != 1 || l[0].Z != 0 || l[0].Hidden {
			t.Errorf("levels at %v = %+v", p, l)
		}
	}
	if l := at(m, 270, 0); len(l) != 0 {
		t.Errorf("levels inside the wall = %+v", l)
	}
}

func TestSampler_ClassifiesWallsAndDrops(t *testing.T) {
	ledge := box{mins: vec{X: 0, Y: -256}, maxs: vec{X: 256, Y: 256, Z: 40}}
	m := build(t, vec{X: -100}, append(room, ledge)...)
	if l := at(m, 254, 0); len(l) != 1 || l[0].Edges[Right] != Wall {
		t.Errorf("against the wall: %+v", l)
	}
	px, py := m.ToPixel(1, 0)
	top := m.Top(int(px), int(py))
	if top == nil || top.Z != 40 || top.Edges[Left] != Drop || top.Edges[Right] != Open {
		t.Errorf("on the ledge's edge: %+v", top)
	}
	px, py = m.ToPixel(-1, 0)
	// The ledge stands lower than the part of the body a wall must block.
	if low := m.Top(int(px), int(py)); low == nil || low.Z != 0 || low.Edges[Right] != Drop {
		t.Errorf("below the ledge: %+v", low)
	}
}

func TestSampler_KeepsEveryLevel(t *testing.T) {
	deck := box{mins: vec{X: -100, Y: -100, Z: 150}, maxs: vec{X: 100, Y: 100, Z: 160}}
	m := build(t, vec{Z: 170}, append(room, deck)...)
	if l := at(m, 0, 0); len(l) != 2 || l[0].Z != 0 || l[1].Z != 160 {
		t.Errorf("levels under the deck = %+v", l)
	}
}

func TestSampler_FindsFloorsUnderClipsAndMeasuresWater(t *testing.T) {
	clip := box{mins: vec{X: -256, Y: -256}, maxs: vec{X: -100, Y: 256, Z: 30}, flags: geom.Invisible}
	pool := box{mins: vec{X: 100, Y: -256}, maxs: vec{X: 256, Y: 256, Z: 20}, flags: geom.Water}
	m := build(t, vec{}, append(room, clip, pool)...)
	if l := at(m, -200, 0); len(l) != 1 || l[0].Z != 30 || !l[0].Hidden {
		t.Errorf("levels on the clip = %+v", l)
	}
	if l := at(m, 200, 0); len(l) != 1 || l[0].Depth != 20 {
		t.Errorf("levels in the pool = %+v", l)
	}
}

func TestSampler_DropBuriedKeepsTheTopOfStackedSolids(t *testing.T) {
	s := newSampler(nil)
	got := s.dropBuried([]Level{{Z: -5}, {Z: 0}, {Z: 10}, {Z: 200}}, 1, 62)
	if len(got) != 3 || got[0].Z != -5 || got[1].Z != 10 || got[2].Z != 200 {
		t.Errorf("dropBuried() = %+v", got)
	}
}

func TestSampler_HighestPicksTheTopWithinBounds(t *testing.T) {
	s := newSampler(nil)
	tops := []float64{0, 50, 100}
	if z, ok := s.highest(tops, 40, 60); !ok || z != 50 {
		t.Errorf("highest(40, 60) = %g, %t", z, ok)
	}
	if _, ok := s.highest(tops, 60, 90); ok {
		t.Error("highest() found a top in an empty range")
	}
	if _, ok := s.highest(tops, -20, -10); ok {
		t.Error("highest() below every top found one")
	}
}

func TestSampler_AddLevelMergesEqualHeights(t *testing.T) {
	s := newSampler(nil)
	out := s.addLevel([]Level{{Z: 99}}, 1, 10, true)
	out = s.addLevel(out, 1, 10, false)
	out = s.addLevel(out, 1, 99, true)
	if len(out) != 3 || out[1].Hidden {
		t.Errorf("addLevel() = %+v, want a visible level at 10 and one past first", out)
	}
}

func TestSampler_TopsMergesCloseSpans(t *testing.T) {
	s := newSampler(nil)
	s.spans = []geom.Span{{Lo: 0, Hi: 10}, {Lo: 12, Hi: 20}, {Lo: 50, Hi: 60, Flags: geom.Water}, {Lo: 100, Hi: 110}}
	if got := s.tops(nil, geom.Water); len(got) != 2 || got[0] != 20 || got[1] != 110 {
		t.Errorf("tops() = %v", got)
	}
	s.spans = nil
	if got := s.tops(nil, 0); len(got) != 0 {
		t.Errorf("tops(no spans) = %v", got)
	}
}

func TestSampler_BlockedNeedsMostOfTheRange(t *testing.T) {
	s := newSampler(nil)
	s.spans = []geom.Span{{Lo: 0, Hi: 15}, {Lo: 0, Hi: 100, Flags: geom.Invisible}}
	if !s.blocked(0, 20) || s.blocked(0, 40) {
		t.Error("blocked() is wrong")
	}
}
