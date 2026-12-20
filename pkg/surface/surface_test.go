package surface

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/geom"
	"github.com/ampersoftware/bsplayout/pkg/walk"
)

type vec = bsp.Vec3

// box is a solid used to put together test scenes.
type box struct {
	mins, maxs vec
	flags      geom.Flags
}

// room is a 512 unit square floor at height 0 with 200 unit walls, its inside
// from -256 to 256.
var room = []box{
	{mins: vec{X: -288, Y: -288, Z: -16}, maxs: vec{X: 288, Y: 288}},
	{mins: vec{X: -288, Y: -288}, maxs: vec{X: -256, Y: 288, Z: 200}},
	{mins: vec{X: 256, Y: -288}, maxs: vec{X: 288, Y: 288, Z: 200}},
	{mins: vec{X: -288, Y: -288}, maxs: vec{X: 288, Y: -256, Z: 200}},
	{mins: vec{X: -288, Y: 256}, maxs: vec{X: 288, Y: 288, Z: 200}},
}

// flooded builds a scene of boxes and floods it from one seed.
func flooded(t *testing.T, seed vec, boxes ...box) (geom.Scene, walk.Grid) {
	t.Helper()
	s := geom.NewScene()
	for _, b := range boxes {
		s.AddBrush([]bsp.Plane{
			{Normal: vec{X: 1}, Dist: b.maxs.X}, {Normal: vec{X: -1}, Dist: -b.mins.X},
			{Normal: vec{Y: 1}, Dist: b.maxs.Y}, {Normal: vec{Y: -1}, Dist: -b.mins.Y},
			{Normal: vec{Z: 1}, Dist: b.maxs.Z}, {Normal: vec{Z: -1}, Dist: -b.mins.Z},
		}, vec{}, vec{}, b.flags)
	}
	if err := s.Index(walk.TF2Player().HalfWidth); err != nil {
		t.Fatal(err)
	}
	g := walk.NewGrid(s, 8, walk.TF2Player())
	if landed, err := g.Flood([]vec{seed}, walk.TF2Player().Moves(), walk.FromSpawn); landed != 1 || err != nil {
		t.Fatalf("Flood() = %d, %v", landed, err)
	}

	return s, g
}

// build floods the boxes and samples them at 4 units a pixel.
func build(t *testing.T, seed vec, boxes ...box) *levelMap {
	t.Helper()
	s, g := flooded(t, seed, boxes...)
	m, err := newBuilder(s, g).build(Options{Unit: 4, Margin: 16})
	if err != nil {
		t.Fatal(err)
	}

	return m
}

// at returns the levels of the pixel at a world position.
func at(m Map, wx, wy float64) []Level {
	px, py := m.ToPixel(wx, wy)

	return m.Levels(int(px), int(py))
}
