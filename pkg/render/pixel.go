package render

import "image/color"

// pixel is the four bytes of a non-premultiplied NRGBA pixel.
type pixel []uint8

// blend composites a colour with opacity a over the pixel.
func (p pixel) blend(c color.NRGBA, a float64) {
	under := float64(p[3]) / 255 * (1 - a)
	total := a + under
	if total <= 0 {
		return
	}
	for i, v := range [3]uint8{c.R, c.G, c.B} {
		p[i] = channel((float64(v)*a + float64(p[i])*under) / total).byte()
	}
	p[3] = channel(total * 255).byte()
}
