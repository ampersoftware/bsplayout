package render

import (
	"image/color"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/walk"
)

func TestDebugDrawer_ReachColoursSpawnFloorsGreen(t *testing.T) {
	g := flooded(t)
	img := newDebugDrawer(g).reach()
	b := img.Bounds()
	center := color.NRGBAModel.Convert(img.At(b.Dx()/2, b.Dy()/2)).(color.NRGBA)
	if center.G <= center.R || center.A != 255 {
		t.Errorf("reached cell = %v", center)
	}
}

func TestDebugDrawer_ReachLeavesUnreachedCellsDark(t *testing.T) {
	fresh := walk.NewGrid(scene(t), 8, walk.TF2Player())
	if err := fresh.LoadAll(); err != nil {
		t.Fatal(err)
	}
	if got := newDebugDrawer(fresh).reach().At(5, 5); got != emptyCell {
		t.Errorf("unreached cell = %v", got)
	}
}

func TestDebugDrawer_HeightsHasOnePixelPerFilledCell(t *testing.T) {
	g := flooded(t)
	a := g.Filled()
	if b := newDebugDrawer(g).heights().Bounds(); b.Dx() != a.X1-a.X0+1 || b.Dy() != a.Y1-a.Y0+1 {
		t.Errorf("bounds = %v for %+v", b, a)
	}
}
