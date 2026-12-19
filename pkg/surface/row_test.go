package surface

import "testing"

func TestRow_StartsWithAnOffsetPerPixelEnd(t *testing.T) {
	if r := newRow(5); len(r.start) != 6 || r.levels != nil {
		t.Errorf("newRow(5) = %+v", r)
	}
}
