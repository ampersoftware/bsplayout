package render

import "testing"

func TestMarker_StencilDrawsADotOrALine(t *testing.T) {
	dot := Marker{X: 5, Y: 5, Radius: 2}.stencil(10, 10)
	if dot.a[5*10+5] != 255 || dot.a[0] != 0 {
		t.Error("the dot is wrong")
	}
	line := Marker{Line: [][2]float64{{0, 5}, {10, 5}}}.stencil(10, 10)
	if line.a[5*10+1] != 255 || line.a[5*10+8] != 255 || line.a[0] != 0 {
		t.Error("the line is wrong")
	}
}
