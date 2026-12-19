package geom

import (
	"math"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestBrush_ColumnFollowsASlopedTop(t *testing.T) {
	s := newScene()
	// A ramp rising 1 unit per unit along X, from 0 to 100.
	n := bsp.Vec3{X: -1, Z: 1}.Scale(1 / math.Sqrt2)
	planes := append(boxPlanes(bsp.Vec3{Z: -10}, bsp.Vec3{X: 100, Y: 100, Z: 100})[:5], bsp.Plane{Normal: n, Dist: 0})
	planes[4] = bsp.Plane{Normal: bsp.Vec3{Z: -1}, Dist: 10}
	s.AddBrush(planes, bsp.Vec3{}, bsp.Vec3{}, 0)
	b := &s.brushes[0]
	lo, hi, nz, ok := b.column(30, 50, 0)
	if !ok || lo != -10 || math.Abs(hi-30) > 1e-9 || math.Abs(nz-1/math.Sqrt2) > 1e-9 {
		t.Errorf("column(point) = %g, %g, %g, %t", lo, hi, nz, ok)
	}
	// A box rests on its uphill edge.
	if _, hi, _, _ = b.column(30, 50, 10); math.Abs(hi-40) > 1e-9 {
		t.Errorf("column(box) top = %g, want 40", hi)
	}
	if _, _, _, ok = b.column(-50, 50, 0); ok {
		t.Error("column() outside the brush reported a span")
	}
}

func TestBrush_EnclosesNeedsVolumeAndPlanes(t *testing.T) {
	b := newBrush(0, bsp.Vec3{}, bsp.Vec3{X: 1, Y: 1, Z: 1})
	if b.encloses() {
		t.Error("a brush without planes encloses something")
	}
	b.planes = make([]plane, 4)
	if !b.encloses() {
		t.Error("a box with planes encloses nothing")
	}
	b.maxs.Z = 0
	if b.encloses() {
		t.Error("a flat brush encloses something")
	}
}
