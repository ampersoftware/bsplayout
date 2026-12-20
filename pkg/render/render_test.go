package render

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/geom"
	"github.com/ampersoftware/bsplayout/pkg/surface"
	"github.com/ampersoftware/bsplayout/pkg/walk"
)

// fakeMap is a surface.Map with its levels set by hand, one unit per pixel.
type fakeMap struct {
	w, h   int
	levels [][]surface.Level
}

func newFakeMap(w, h int) *fakeMap {
	return &fakeMap{w: w, h: h, levels: make([][]surface.Level, w*h)}
}

func (m *fakeMap) Unit() float64                      { return 1 }
func (m *fakeMap) MinX() float64                      { return 0 }
func (m *fakeMap) MaxY() float64                      { return float64(m.h) }
func (m *fakeMap) Width() int                         { return m.w }
func (m *fakeMap) Height() int                        { return m.h }
func (m *fakeMap) Center(x, y int) (float64, float64) { return float64(x) + 0.5, float64(m.h-y) - 0.5 }
func (m *fakeMap) ToPixel(wx, wy float64) (float64, float64) {
	return wx, float64(m.h) - wy
}

func (m *fakeMap) Levels(x, y int) []surface.Level {
	if x < 0 || y < 0 || x >= m.w || y >= m.h {
		return nil
	}

	return m.levels[y*m.w+x]
}

func (m *fakeMap) Top(x, y int) *surface.Level {
	l := m.Levels(x, y)
	if len(l) == 0 {
		return nil
	}

	return &l[len(l)-1]
}

func (m *fakeMap) Near(x, y int, z float32) *surface.Level {
	for i, l := range m.Levels(x, y) {
		if d := l.Z - z; d <= surface.StepHeight && d >= -surface.StepHeight {
			return &m.Levels(x, y)[i]
		}
	}

	return nil
}

// fill sets one level on every pixel of a rectangle, ends excluded.
func (m *fakeMap) fill(x0, y0, x1, y1 int, l surface.Level) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			m.levels[y*m.w+x] = append(m.levels[y*m.w+x], l)
		}
	}
}

// edge marks a side of every level in a column or row of pixels.
func (m *fakeMap) edge(x0, y0, x1, y1 int, side surface.Side, e surface.Edge) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			for i := range m.levels[y*m.w+x] {
				m.levels[y*m.w+x][i].Edges[side] = e
			}
		}
	}
}

// scene returns an indexed 256 unit floor at height 0.
func scene(t *testing.T) geom.Scene {
	t.Helper()
	s := geom.NewScene()
	s.AddBrush([]bsp.Plane{
		{Normal: bsp.Vec3{X: 1}, Dist: 128}, {Normal: bsp.Vec3{X: -1}, Dist: 128},
		{Normal: bsp.Vec3{Y: 1}, Dist: 128}, {Normal: bsp.Vec3{Y: -1}, Dist: 128},
		{Normal: bsp.Vec3{Z: 1}, Dist: 0}, {Normal: bsp.Vec3{Z: -1}, Dist: 16},
	}, bsp.Vec3{}, bsp.Vec3{}, 0)
	if err := s.Index(walk.TF2Player().HalfWidth); err != nil {
		t.Fatal(err)
	}

	return s
}

// flooded returns a walk grid flooded over the scene from its middle.
func flooded(t *testing.T) walk.Grid {
	t.Helper()
	g := walk.NewGrid(scene(t), 8, walk.TF2Player())
	if _, err := g.Flood([]bsp.Vec3{{}}, walk.TF2Player().Moves(), walk.FromSpawn); err != nil {
		t.Fatal(err)
	}

	return g
}
