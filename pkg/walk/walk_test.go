package walk

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/geom"
)

type vec = bsp.Vec3

// tf2 is the player most tests walk with.
var tf2 = TF2Player()

// box is a solid used to put together test scenes.
type box struct {
	mins, maxs vec
	flags      geom.Flags
}

// wedge is a ramp that rises along +X from x0 to x1 by height, 512 wide.
type wedge struct{ x0, x1, height float64 }

// ground is the floor the scenes lie on, from -512 to 512 with its top at 0.
var ground = box{mins: vec{X: -512, Y: -256, Z: -16}, maxs: vec{X: 512, Y: 256}}

// scene builds and indexes a scene of boxes and wedges.
func scene(t *testing.T, boxes []box, wedges ...wedge) geom.Scene {
	t.Helper()
	s := geom.NewScene()
	for _, b := range boxes {
		s.AddBrush([]bsp.Plane{
			{Normal: vec{X: 1}, Dist: b.maxs.X}, {Normal: vec{X: -1}, Dist: -b.mins.X},
			{Normal: vec{Y: 1}, Dist: b.maxs.Y}, {Normal: vec{Y: -1}, Dist: -b.mins.Y},
			{Normal: vec{Z: 1}, Dist: b.maxs.Z}, {Normal: vec{Z: -1}, Dist: -b.mins.Z},
		}, vec{}, vec{}, b.flags)
	}
	for _, w := range wedges {
		slope := vec{X: -w.height, Z: w.x1 - w.x0}
		slope = slope.Scale(1 / slope.Len())
		s.AddBrush([]bsp.Plane{
			{Normal: slope, Dist: slope.X * w.x0},
			{Normal: vec{X: 1}, Dist: w.x1}, {Normal: vec{X: -1}, Dist: -w.x0},
			{Normal: vec{Y: 1}, Dist: 256}, {Normal: vec{Y: -1}, Dist: 256},
			{Normal: vec{Z: 1}, Dist: w.height}, {Normal: vec{Z: -1}, Dist: 16},
		}, vec{}, vec{}, 0)
	}
	if err := s.Index(tf2.HalfWidth); err != nil {
		t.Fatal(err)
	}

	return s
}

// flooded floods a scene from one seed with the TF2 player. The seed must land.
func flooded(t *testing.T, seed vec, boxes []box, wedges ...wedge) *grid {
	t.Helper()

	return floodedAs(t, tf2, seed, boxes, wedges...)
}

// floodedAs floods a scene from one seed, which must land.
func floodedAs(t *testing.T, player Player, seed vec, boxes []box, wedges ...wedge) *grid {
	t.Helper()
	g := newGrid(scene(t, boxes, wedges...), 8, player)
	landed, err := g.Flood([]vec{seed}, player.Moves(), FromSpawn)
	if err != nil {
		t.Fatal(err)
	}
	if landed != 1 {
		t.Fatal("the seed did not land")
	}

	return g
}

// reachedAt reports whether the floor at exactly this height was reached.
func reachedAt(g Grid, p vec) bool {
	for _, f := range g.Floors(g.CellAt(p.X, p.Y)) {
		if d := float64(f.Z) - p.Z; d < 1 && d > -1 {
			return f.Reached()
		}
	}

	return false
}
