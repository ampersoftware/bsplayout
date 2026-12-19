package render

import (
	"image"
	"image/color"
)

func newMask(w, h int) *mask {
	return &mask{w: w, h: h, a: make([]uint8, w*h)}
}

// mask is an antialiased stencil. Overlapping strokes do not add up, so joints
// look the same as the rest of the line.
type mask struct {
	w, h int
	a    []uint8
}

// stroke draws a line with round caps and joints.
func (m *mask) stroke(line polyline, width float64) {
	r := width / 2
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		x0, x1 := max(0, int(min(a.x, b.x)-r-1)), min(m.w-1, int(max(a.x, b.x)+r+1))
		y0, y1 := max(0, int(min(a.y, b.y)-r-1)), min(m.h-1, int(max(a.y, b.y)+r+1))
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				d := newPoint(float64(x)+0.5, float64(y)+0.5).distance(a, b)
				if c := min(1, r+0.5-d); c > 0 {
					m.a[y*m.w+x] = max(m.a[y*m.w+x], uint8(c*255+0.5))
				}
			}
		}
	}
}

// paint blends a colour into an image of the same size wherever the mask is
// set. With translucent set the colour's own alpha scales the mask.
func (m *mask) paint(img *image.NRGBA, c color.NRGBA, translucent bool) {
	for i, a := range m.a {
		if a == 0 {
			continue
		}
		opacity := float64(a) / 255
		if translucent {
			opacity = float64(a) / 255 * float64(c.A) / 255
		}
		pixel(img.Pix[i*4:i*4+4]).blend(c, opacity)
	}
}
