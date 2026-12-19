package render

import "image/color"

// Marker is a dot or outline on the debug overlay, in pixels.
type Marker struct {
	X, Y   float64
	Radius float64
	// Line is drawn instead of a dot when set.
	Line  [][2]float64
	Color color.NRGBA
}

// stencil returns the marker drawn on a mask of the given size.
func (m Marker) stencil(w, h int) *mask {
	s := newMask(w, h)
	if len(m.Line) > 0 {
		line := make(polyline, len(m.Line))
		for i, p := range m.Line {
			line[i] = newPoint(p[0], p[1])
		}
		s.stroke(line, 2)
	} else {
		p := newPoint(m.X, m.Y)
		s.stroke(polyline{p, p}, 2*m.Radius)
	}

	return s
}
