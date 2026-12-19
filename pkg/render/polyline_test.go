package render

import (
	"math"
	"testing"
)

func TestPolyline_SimplifyStraightensStairs(t *testing.T) {
	var stairs polyline
	for i := range 10 {
		stairs = append(stairs, newPoint(float64(i), float64(i)), newPoint(float64(i+1), float64(i)))
	}
	got := stairs.simplify(0.8)
	if len(got) != 2 || got[0] != stairs[0] || got[1] != stairs[len(stairs)-1] {
		t.Errorf("simplify() = %v", got)
	}
	corner := polyline{newPoint(0, 0), newPoint(10, 0), newPoint(10, 10)}
	if got = corner.simplify(0.8); len(got) != 3 {
		t.Errorf("simplify() dropped a corner: %v", got)
	}
	if short := (polyline{newPoint(0, 0), newPoint(1, 1)}); len(short.simplify(1)) != 2 {
		t.Error("simplify() changed a segment")
	}
}

func TestPolyline_DashAlternatesPiecesAndGaps(t *testing.T) {
	line := polyline{newPoint(0, 0), newPoint(10, 0), newPoint(10, 13)}
	pieces := line.dash(6, 4)
	if len(pieces) != 3 {
		t.Fatalf("dash() = %v", pieces)
	}
	length := func(l polyline) float64 {
		n := 0.0
		for i := 1; i < len(l); i++ {
			n += math.Hypot(l[i].x-l[i-1].x, l[i].y-l[i-1].y)
		}
		return n
	}
	// 0-6 on, 6-10 off, 10-16 on round the corner, 16-20 off, 20-23 on.
	for i, want := range []float64{6, 6, 3} {
		if got := length(pieces[i]); math.Abs(got-want) > 1e-9 {
			t.Errorf("piece %d is %g long, want %g", i, got, want)
		}
	}
	if pieces[1][0] != newPoint(10, 0) || pieces[1][len(pieces[1])-1] != newPoint(10, 6) {
		t.Errorf("the second piece does not start at the corner: %v", pieces[1])
	}
}
