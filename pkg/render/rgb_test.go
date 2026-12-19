package render

import (
	"image/color"
	"testing"
)

func TestRgb_MixMovesTowardsTheOther(t *testing.T) {
	if got := (rgb{0, 100, 200}).mix(rgb{100, 100, 0}, 0.25); got != (rgb{25, 100, 150}) {
		t.Errorf("mix() = %v", got)
	}
}

func TestRgb_LitScalesAndClamps(t *testing.T) {
	if got := (rgb{100, 200, 10}).lit(1.5); got != (color.NRGBA{150, 255, 15, 255}) {
		t.Errorf("lit() = %v", got)
	}
}
