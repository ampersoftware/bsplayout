package geom

import (
	"math"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestTriangle_NewTriangleRejectsDegenerateOnes(t *testing.T) {
	if _, ok := newTriangle(bsp.Vec3{}, bsp.Vec3{X: 1}, bsp.Vec3{X: 2}, 0); ok {
		t.Error("a line was accepted")
	}
	tri, ok := newTriangle(bsp.Vec3{}, bsp.Vec3{X: 10}, bsp.Vec3{Y: 10, Z: 10}, Sky)
	if !ok || !tri.flat || tri.slopeY != 1 || tri.slopeX != 0 || tri.flags != Sky || math.Abs(tri.nz-1/math.Sqrt2) > 1e-9 {
		t.Errorf("newTriangle() = %+v", tri)
	}
}

func TestTriangle_ColumnInterpolatesAndGrowsByTheBox(t *testing.T) {
	tri, _ := newTriangle(bsp.Vec3{}, bsp.Vec3{X: 100}, bsp.Vec3{Y: 100, Z: 100}, 0)
	if lo, hi, ok := tri.column(10, 20, 0); !ok || lo != 20 || hi != 20 {
		t.Errorf("column(point) = %g, %g, %t", lo, hi, ok)
	}
	if lo, hi, ok := tri.column(20, 30, 5); !ok || lo != 25 || hi != 35 {
		t.Errorf("column(box inside) = %g, %g, %t", lo, hi, ok)
	}
	if _, _, ok := tri.column(80, 80, 0); ok {
		t.Error("column() past the hypotenuse hit")
	}
}

func TestTriangle_ColumnClipsAtTheEdges(t *testing.T) {
	tri, _ := newTriangle(bsp.Vec3{}, bsp.Vec3{X: 100}, bsp.Vec3{Y: 100, Z: 100}, 0)
	lo, hi, ok := tri.column(-2, 50, 4)
	if !ok || lo < 46-1e-9 || hi > 54+1e-9 || hi-lo < 7 {
		t.Errorf("column(box over the edge) = %g, %g, %t", lo, hi, ok)
	}
}

func TestTriangle_SteepWallsOnlyBlockBoxes(t *testing.T) {
	wall, ok := newTriangle(bsp.Vec3{}, bsp.Vec3{X: 100}, bsp.Vec3{Z: 100}, 0)
	if !ok || wall.flat {
		t.Fatalf("newTriangle() = %+v, %t", wall, ok)
	}
	if _, _, hit := wall.column(10, 0, 0); hit {
		t.Error("a point hit a wall without thickness")
	}
	// The box reaches back to x=6, where the wall is 94 high.
	if lo, hi, hit := wall.column(10, 2, 4); !hit || lo != 0 || hi != 94 {
		t.Errorf("column(box) = %g, %g, %t", lo, hi, hit)
	}
}
