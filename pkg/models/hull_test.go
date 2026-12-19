package models

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestBoxHull_HasTheEightCorners(t *testing.T) {
	h := BoxHull(bsp.Vec3{X: -1, Y: -2, Z: -3}, bsp.Vec3{X: 1, Y: 2, Z: 3})
	if len(h.Points) != 8 || len(h.Triangles) != 0 {
		t.Fatalf("%d points, %d triangles", len(h.Points), len(h.Triangles))
	}
	if h.Points[0] != (bsp.Vec3{X: -1, Y: -2, Z: -3}) || h.Points[7] != (bsp.Vec3{X: 1, Y: 2, Z: 3}) || h.Points[5] != (bsp.Vec3{X: 1, Y: -2, Z: 3}) {
		t.Errorf("points = %v", h.Points)
	}
}

func TestHull_BoundsSpanThePoints(t *testing.T) {
	mins, maxs := BoxHull(bsp.Vec3{X: -1, Y: -2, Z: -3}, bsp.Vec3{X: 1, Y: 2, Z: 3}).Bounds()
	if mins != (bsp.Vec3{X: -1, Y: -2, Z: -3}) || maxs != (bsp.Vec3{X: 1, Y: 2, Z: 3}) {
		t.Errorf("Bounds() = %v, %v", mins, maxs)
	}
	if mins, maxs = newHull().Bounds(); mins != (bsp.Vec3{}) || maxs != (bsp.Vec3{}) {
		t.Errorf("empty Bounds() = %v, %v", mins, maxs)
	}
}
