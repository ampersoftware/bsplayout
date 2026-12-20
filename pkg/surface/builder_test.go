package surface

import (
	stderrors "errors"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/geom"
	"github.com/ampersoftware/bsplayout/pkg/walk"
)

func TestBuilder_FramesTheReachedArea(t *testing.T) {
	m := build(t, vec{}, room...)
	// The reached cells reach to 256 less the player's half width, the window
	// and margin go beyond.
	if m.MinX() > -256 || m.MaxY() < 256 || m.Width()*4 > 700 || m.Height() != m.Width() {
		t.Errorf("frame = %g, %g, %dx%d", m.MinX(), m.MaxY(), m.Width(), m.Height())
	}
	if int(m.MinX())%4 != 0 || int(m.MaxY())%4 != 0 {
		t.Error("the frame is not aligned to pixels")
	}
}

func TestBuilder_FailsWithoutAReachedFloor(t *testing.T) {
	s := geom.NewScene()
	s.AddBrush(nil, vec{}, vec{}, 0)
	scene, _ := flooded(t, vec{}, room...)
	if _, err := newBuilder(scene, walk.NewGrid(scene, 8, walk.TF2Player())).build(Options{Unit: 4}); !stderrors.Is(err, ErrNothingReached) {
		t.Errorf("build() = %v, want ErrNothingReached", err)
	}
}

func TestBuilder_CapsTheImageSize(t *testing.T) {
	scene, grid := flooded(t, vec{}, room...)
	if _, err := newBuilder(scene, grid).build(Options{Unit: 0.01}); !stderrors.Is(err, ErrTooLarge) {
		t.Errorf("build() = %v, want ErrTooLarge", err)
	}
}

func TestBuilder_IsNearOnlyAroundReachedCells(t *testing.T) {
	scene, grid := flooded(t, vec{}, room...)
	b := newBuilder(scene, grid)
	if err := b.frame(Options{Unit: 4}); err != nil {
		t.Fatal(err)
	}
	b.markNear()
	if !b.isNear(grid.CellAt(0, 0)) || !b.isNear(grid.CellAt(250, 0)) {
		t.Error("cells next to the reached ones are not near")
	}
	if b.isNear(grid.CellAt(1000, 0)) {
		t.Error("a far cell is near")
	}
}
