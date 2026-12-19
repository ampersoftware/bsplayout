package surface

import "testing"

func TestLevelMap_ToPixelIsTheInverseOfCenter(t *testing.T) {
	m := newLevelMap(4, -100, 200, 50, 75)
	if m.Unit() != 4 || m.MinX() != -100 || m.MaxY() != 200 || m.Width() != 50 || m.Height() != 75 {
		t.Error("frame accessors are wrong")
	}
	wx, wy := m.Center(3, 7)
	if wx != -86 || wy != 170 {
		t.Errorf("Center(3, 7) = %g, %g", wx, wy)
	}
	if px, py := m.ToPixel(wx, wy); px != 3.5 || py != 7.5 {
		t.Errorf("ToPixel() = %g, %g, want the pixel middle", px, py)
	}
	if px, py := m.ToPixel(-100, 200); px != 0 || py != 0 {
		t.Errorf("ToPixel(corner) = %g, %g", px, py)
	}
}

func TestLevelMap_LevelsTopAndNear(t *testing.T) {
	m := newLevelMap(1, 0, 0, 2, 1)
	m.rows[0] = row{start: []uint32{0, 0, 3}, levels: []Level{{Z: 0}, {Z: 30}, {Z: 100}}}
	if m.Levels(0, 0) == nil || len(m.Levels(0, 0)) != 0 || m.Top(0, 0) != nil {
		t.Error("an empty pixel has levels")
	}
	if len(m.Levels(1, 0)) != 3 || m.Top(1, 0).Z != 100 {
		t.Error("Levels or Top is wrong")
	}
	if m.Levels(-1, 0) != nil || m.Levels(2, 0) != nil || m.Levels(0, 1) != nil {
		t.Error("Levels() outside the image is not nil")
	}
	if l := m.Near(1, 0, 20); l == nil || l.Z != 30 {
		t.Errorf("Near(20) = %v, want the closest", l)
	}
	if l := m.Near(1, 0, 60); l != nil {
		t.Errorf("Near(60) = %v, want nothing within a step", l)
	}
}
