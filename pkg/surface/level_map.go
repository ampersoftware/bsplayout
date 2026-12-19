package surface

import "math"

var _ Map = (*levelMap)(nil)

func newLevelMap(unit, minX, maxY float64, width, height int) *levelMap {
	return &levelMap{unit: unit, minX: minX, maxY: maxY, width: width, height: height, rows: make([]row, height)}
}

// levelMap is a Map stored row by row.
type levelMap struct {
	unit          float64
	minX, maxY    float64
	width, height int

	rows []row
}

func (m *levelMap) Unit() float64 { return m.unit }
func (m *levelMap) MinX() float64 { return m.minX }
func (m *levelMap) MaxY() float64 { return m.maxY }
func (m *levelMap) Width() int    { return m.width }
func (m *levelMap) Height() int   { return m.height }

func (m *levelMap) Center(x, y int) (wx, wy float64) {
	return m.minX + (float64(x)+0.5)*m.unit, m.maxY - (float64(y)+0.5)*m.unit
}

func (m *levelMap) ToPixel(wx, wy float64) (px, py float64) {
	return (wx - m.minX) / m.unit, (m.maxY - wy) / m.unit
}

func (m *levelMap) Levels(x, y int) []Level {
	if x < 0 || y < 0 || x >= m.width || y >= m.height {
		return nil
	}
	r := &m.rows[y]

	return r.levels[r.start[x]:r.start[x+1]]
}

func (m *levelMap) Top(x, y int) *Level {
	l := m.Levels(x, y)
	if len(l) == 0 {
		return nil
	}

	return &l[len(l)-1]
}

func (m *levelMap) Near(x, y int, z float32) *Level {
	var best *Level
	levels := m.Levels(x, y)
	for i := range levels {
		d := math.Abs(float64(levels[i].Z - z))
		if d <= StepHeight && (best == nil || d < math.Abs(float64(best.Z-z))) {
			best = &levels[i]
		}
	}

	return best
}
