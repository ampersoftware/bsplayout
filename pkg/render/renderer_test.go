package render

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/surface"
)

func TestRenderer_HeightRangeWidensFlatMaps(t *testing.T) {
	m := newFakeMap(10, 10)
	m.fill(0, 0, 10, 10, surface.Level{Z: 100})
	r := newRenderer(m)
	r.heightRange()
	if r.lo != 100-minRange/2 || r.hi != 100+minRange/2 {
		t.Errorf("range = %g..%g", r.lo, r.hi)
	}
	empty := newRenderer(newFakeMap(4, 4))
	empty.heightRange()
	if empty.lo != 0 || empty.hi != 0 {
		t.Error("an empty map got a range")
	}
}

func TestRenderer_ShadesByHeightAndWater(t *testing.T) {
	m := newFakeMap(30, 1)
	m.fill(0, 0, 10, 1, surface.Level{Z: 0})
	m.fill(10, 0, 20, 1, surface.Level{Z: 1000})
	m.fill(20, 0, 30, 1, surface.Level{Z: 0, Depth: 50})
	img := newRenderer(m).draw()
	low, high, wet := img.NRGBAAt(2, 0), img.NRGBAAt(15, 0), img.NRGBAAt(25, 0)
	if low.R >= high.R || low.A != 255 {
		t.Errorf("low %v is not darker than high %v", low, high)
	}
	if wet.B <= wet.R {
		t.Errorf("water %v is not blue", wet)
	}
}

func TestRenderer_LeavesEmptyPixelsClear(t *testing.T) {
	m := newFakeMap(20, 20)
	m.fill(5, 5, 15, 15, surface.Level{})
	img := newRenderer(m).draw()
	if img.NRGBAAt(0, 0).A != 0 {
		t.Error("an empty pixel was painted")
	}
	// The border around the floor is drawn on the empty side too.
	if img.NRGBAAt(4, 10).A == 0 {
		t.Error("the border was not drawn")
	}
}

func TestRenderer_DrawsWallsDarkAndFillsThinOnes(t *testing.T) {
	m := newFakeMap(40, 10)
	m.fill(0, 0, 18, 10, surface.Level{})
	m.fill(22, 0, 40, 10, surface.Level{})
	m.edge(17, 0, 18, 10, surface.Right, surface.Wall)
	m.edge(22, 0, 23, 10, surface.Left, surface.Wall)
	img := newRenderer(m).draw()
	if got := img.NRGBAAt(20, 5); got != wallColor {
		t.Errorf("gap between walls = %v, want it filled", got)
	}
	if got := img.NRGBAAt(17, 5); got.R > 60 {
		t.Errorf("pixel at the wall = %v, want the wall line", got)
	}
}

func TestRenderer_CollectSortsBordersByKind(t *testing.T) {
	m := newFakeMap(4, 1)
	m.fill(0, 0, 1, 1, surface.Level{Z: 0})
	m.fill(1, 0, 2, 1, surface.Level{Z: 10})
	m.fill(2, 0, 3, 1, surface.Level{Z: 100})
	stairs, hidden, ledges, borders, walls := newRenderer(m).collect()
	if !stairs.has(1, 0, 1) || !ledges.has(2, 0, 1) {
		t.Error("the stair or the ledge is missing")
	}
	if stairs.has(2, 0, 1) || walls.degree(1, 0) != 0 || hidden.degree(1, 0) != 0 {
		t.Error("a border has the wrong kind")
	}
	if !borders.has(3, 0, 1) {
		t.Error("the outline next to the empty pixel is missing")
	}
}

func TestRenderer_CoveredLooksAtTheLevelsBelowTheTop(t *testing.T) {
	r := newRenderer(newFakeMap(1, 1))
	below := surface.Level{}
	below.Edges[surface.Left] = surface.Drop
	if !r.covered([]surface.Level{below, {Z: 200}}, surface.Left) {
		t.Error("an edge under the top was missed")
	}
	if r.covered([]surface.Level{below}, surface.Left) || r.covered([]surface.Level{below, {}}, surface.Right) {
		t.Error("covered() is true without a covered edge")
	}
}
