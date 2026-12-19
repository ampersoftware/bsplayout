package render

import "testing"

func TestPoint_DistanceIsToTheNearestPointOfTheSegment(t *testing.T) {
	a, b := newPoint(0, 0), newPoint(10, 0)
	for _, tc := range []struct {
		p    point
		want float64
	}{
		{newPoint(5, 3), 3}, {newPoint(-3, 4), 5}, {newPoint(13, 4), 5}, {newPoint(5, 0), 0},
	} {
		if got := tc.p.distance(a, b); got != tc.want {
			t.Errorf("distance(%v) = %g, want %g", tc.p, got, tc.want)
		}
	}
	if got := newPoint(3, 4).distance(a, a); got != 5 {
		t.Errorf("distance to a point = %g", got)
	}
}
