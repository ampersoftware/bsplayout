package layout

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestTransform_MapsWorldToPixelCorners(t *testing.T) {
	m := frame{unit: 4, minX: -1000, maxY: 600}
	tr := newTransform(m)
	for _, tc := range []struct {
		world bsp.Vec3
		want  Pixel
	}{
		{bsp.Vec3{X: -1000, Y: 600}, Pixel{0, 0}},
		{bsp.Vec3{X: 1000, Y: -600}, Pixel{500, 300}},
		{bsp.Vec3{X: -998, Y: 598, Z: 50}, Pixel{0.5, 0.5}},
		{bsp.Vec3{}, Pixel{250, 150}},
	} {
		if got := tr.Apply(tc.world); got != tc.want {
			t.Errorf("%v = %v, want %v", tc.world, got, tc.want)
		}
	}

	// North is up, east is right.
	if tr.ScaleY >= 0 || tr.ScaleX <= 0 || tr.UnitsPerPixel != 4 {
		t.Errorf("scales %g, %g", tr.ScaleX, tr.ScaleY)
	}

	// It must agree with how the image itself is addressed.
	wx, wy := m.Center(123, 45)
	if got := tr.Apply(bsp.Vec3{X: wx, Y: wy}); got != (Pixel{123.5, 45.5}) {
		t.Errorf("centre of pixel 123, 45 = %v", got)
	}
}
