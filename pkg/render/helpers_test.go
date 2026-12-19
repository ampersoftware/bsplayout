package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/surface"
)

func TestDraw_IsTheSizeOfTheMap(t *testing.T) {
	m := newFakeMap(7, 3)
	m.fill(0, 0, 7, 3, surface.Level{})
	if b := Draw(m).Bounds(); b.Dx() != 7 || b.Dy() != 3 {
		t.Errorf("bounds = %v", b)
	}
}

func TestDebugOverlay_DrawsMarkersOverALightBackground(t *testing.T) {
	layout := image.NewNRGBA(image.Rect(0, 0, 20, 20))
	red := color.NRGBA{255, 0, 0, 255}
	img := DebugOverlay(layout, []Marker{{X: 10, Y: 10, Radius: 3, Color: red}})
	if got := img.At(0, 0); got != overlayBackground {
		t.Errorf("background = %v", got)
	}
	if got := img.At(10, 10); got != red {
		t.Errorf("marker = %v", got)
	}
}

func TestDebugHeightsAndReach_DrawTheGrid(t *testing.T) {
	g := flooded(t)
	if DebugHeights(g).Bounds().Empty() || DebugReach(g).Bounds().Empty() {
		t.Error("a debug image is empty")
	}
}
