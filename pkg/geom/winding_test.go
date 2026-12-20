package geom

import (
	"math"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestWinding_StartsAsASquareOnThePlane(t *testing.T) {
	for _, p := range []bsp.Plane{{Normal: bsp.Vec3{Z: 1}, Dist: 5}, {Normal: bsp.Vec3{X: 0.6, Y: 0.8}, Dist: -3}} {
		w := newWinding(p, 100)
		if len(w) != 4 {
			t.Fatalf("%v: %d corners", p, len(w))
		}
		for _, v := range w {
			if d := p.Normal.Dot(v) - p.Dist; math.Abs(d) > 1e-9 {
				t.Errorf("%v: corner %v is %g off the plane", p, v, d)
			}
		}
		// The corners turn clockwise seen from the front.
		if n := w[1].Sub(w[0]).Cross(w[2].Sub(w[0])); n.Dot(p.Normal) >= 0 {
			t.Errorf("%v: winding turns the wrong way, normal %v", p, n)
		}
	}
}

func TestWinding_ClipKeepsThePartBehindThePlane(t *testing.T) {
	w := newWinding(bsp.Plane{Normal: bsp.Vec3{Z: 1}}, 10)
	half := w.clip(bsp.Plane{Normal: bsp.Vec3{X: 1}, Dist: 4})
	if len(half) != 4 {
		t.Fatalf("clip() = %v", half)
	}
	for _, v := range half {
		if v.X > 4+1e-9 {
			t.Errorf("corner %v is in front of the plane", v)
		}
	}
	if got := w.clip(bsp.Plane{Normal: bsp.Vec3{X: 1}, Dist: 20}); len(got) != len(w) {
		t.Errorf("clip() behind = %v, want the winding unchanged", got)
	}
	if got := w.clip(bsp.Plane{Normal: bsp.Vec3{X: 1}, Dist: -20}); got != nil {
		t.Errorf("clip() in front = %v, want nil", got)
	}
	if got := w.clip(bsp.Plane{Normal: bsp.Vec3{X: 1}, Dist: -10}); got != nil {
		t.Errorf("clip() at an edge = %v, want nil", got)
	}
}
