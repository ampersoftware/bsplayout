package bsp

import (
	"math"
	"testing"
)

func TestIndexRange_WithinChecksBothEndsWithoutOverflow(t *testing.T) {
	for _, tc := range []struct {
		first, count int32
		n            int
		want         bool
	}{
		{0, 0, 0, true}, {0, 4, 4, true}, {1, 4, 4, false}, {-1, 1, 4, false}, {0, -1, 4, false},
		{math.MaxInt32, math.MaxInt32, 10, false},
	} {
		if got := newIndexRange(tc.first, tc.count).within(tc.n); got != tc.want {
			t.Errorf("%d+%d within %d = %t, want %t", tc.first, tc.count, tc.n, got, tc.want)
		}
	}
}
