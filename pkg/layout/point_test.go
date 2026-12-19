package layout

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestPoint_NewPointRoundsEveryAxis(t *testing.T) {
	if got := newPoint(bsp.Vec3{X: 1.00049, Y: -2.0006, Z: 3}); got != (Point{X: 1, Y: -2.001, Z: 3}) {
		t.Errorf("newPoint() = %+v", got)
	}
}
