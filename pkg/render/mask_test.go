package render

import (
	"image"
	"image/color"
	"testing"
)

func TestMask_StrokeCoversTheLineAndNotMuchMore(t *testing.T) {
	m := newMask(20, 20)
	m.stroke(polyline{newPoint(4, 10), newPoint(16, 10)}, 3)
	if m.a[10*20+10] != 255 || m.a[9*20+10] != 255 {
		t.Errorf("on the line: %d, %d", m.a[10*20+10], m.a[9*20+10])
	}
	if m.a[5*20+10] != 0 || m.a[10*20+1] != 0 {
		t.Error("the stroke reaches too far")
	}
	before := m.a[10*20+10]
	m.stroke(polyline{newPoint(10, 2), newPoint(10, 18)}, 3)
	if m.a[10*20+10] != before {
		t.Error("overlapping strokes add up")
	}
}

func TestMask_PaintBlendsWhereSet(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.SetNRGBA(0, 0, color.NRGBA{0, 0, 0, 255})
	img.SetNRGBA(1, 0, color.NRGBA{0, 0, 0, 255})
	m := newMask(2, 1)
	m.a[0] = 255
	m.paint(img, color.NRGBA{200, 100, 50, 128}, true)
	if got := img.NRGBAAt(0, 0); got.R != 100 || got.A != 255 {
		t.Errorf("painted pixel = %v", got)
	}
	if got := img.NRGBAAt(1, 0); got.R != 0 {
		t.Errorf("unset pixel = %v", got)
	}
	m.paint(img, color.NRGBA{200, 100, 50, 0}, false)
	if got := img.NRGBAAt(0, 0); got.R != 200 {
		t.Errorf("opaque paint = %v, want the alpha ignored", got)
	}
}
