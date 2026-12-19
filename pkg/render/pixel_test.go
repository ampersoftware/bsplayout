package render

import (
	"image/color"
	"testing"
)

func TestPixel_BlendCompositesOver(t *testing.T) {
	p := pixel{0, 0, 0, 255}
	p.blend(color.NRGBA{R: 255}, 0.5)
	if p[0] != 128 || p[3] != 255 {
		t.Errorf("over opaque = %v", p)
	}
	clear := pixel{0, 0, 0, 0}
	clear.blend(color.NRGBA{G: 200}, 0.5)
	if clear[1] != 200 || clear[3] != 128 {
		t.Errorf("over transparent = %v", clear)
	}
	untouched := pixel{1, 2, 3, 0}
	untouched.blend(color.NRGBA{R: 255}, 0)
	if untouched[0] != 1 {
		t.Errorf("zero opacity changed the pixel: %v", untouched)
	}
}
