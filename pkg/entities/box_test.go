package entities

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestBox_CenterIsTheMiddle(t *testing.T) {
	if c := newBox(bsp.Vec3{X: -2, Y: 0, Z: 4}, bsp.Vec3{X: 2, Y: 10, Z: 8}).Center(); c != (bsp.Vec3{X: 0, Y: 5, Z: 6}) {
		t.Errorf("Center() = %v", c)
	}
}
