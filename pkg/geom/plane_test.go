package geom

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestPlane_NewPlaneMeasuresHowFarABoxReachesAlongIt(t *testing.T) {
	p := newPlane(bsp.Vec3{X: 0.6, Y: -0.8}, 5)
	if p.x != 0.6 || p.y != -0.8 || p.z != 0 || p.dist != 5 {
		t.Errorf("newPlane() = %+v", p)
	}
	// A box's corner reaches |x|+|y| per unit of half width along the normal.
	if p.spread != 1.4 {
		t.Errorf("spread = %g, want 1.4", p.spread)
	}
	if up := newPlane(bsp.Vec3{Z: 1}, 0); up.spread != 0 {
		t.Errorf("spread of a level plane = %g", up.spread)
	}
}
