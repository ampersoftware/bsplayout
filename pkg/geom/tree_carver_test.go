package geom

import (
	"encoding/binary"
	stderrors "errors"
	"math"
	"strings"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestTreeCarver_TurnsEachSolidLeafIntoASolidThatGrowsByTheBox(t *testing.T) {
	file := parseGoldSrc(t, goldSrcRoom)
	s := newScene()
	c := newTreeCarver(file, s)
	if err := c.carve(0, bsp.Vec3{}, maxHullWork, everySolid); err != nil {
		t.Fatal(err)
	}
	if c.cells == 0 || c.dropped != 0 {
		t.Fatalf("%d cells, %d dropped", c.cells, c.dropped)
	}
	if err := s.Index(16); err != nil {
		t.Fatal(err)
	}

	// top returns the highest solid in a column below z.
	top := func(x, y, half, z float64) float64 {
		best := math.Inf(-1)
		for _, sp := range s.Column(nil, x, y, half) {
			if sp.Hi <= z {
				best = max(best, sp.Hi)
			}
		}

		return best
	}
	if got := top(0, 0, 0, 100); math.Abs(got) > 1e-6 {
		t.Errorf("floor at the middle = %g, want 0", got)
	}
	if got := top(-75, -75, 0, 300); math.Abs(got-200) > 1e-6 {
		t.Errorf("pillar top = %g, want 200", got)
	}
	// A box 16 wide each way touches the pillar from 16 units off its side.
	if got := top(-34, -75, 16, 300); math.Abs(got-200) > 1e-6 {
		t.Errorf("pillar beside its edge = %g, want 200", got)
	}
	if got := top(-33, -75, 16, 300); got > 1e-6 {
		t.Errorf("pillar past its grown edge = %g, want the floor", got)
	}
	// The pool is water, which everySolid leaves out.
	if got := top(150, 150, 0, 100); math.Abs(got) > 1e-6 {
		t.Errorf("pool = %g, want the floor under it", got)
	}
}

func TestTreeCarver_PlacesModelsAtTheirOrigin(t *testing.T) {
	file := parseGoldSrc(t, goldSrcRoom)
	s := newScene()
	if err := newTreeCarver(file, s).carve(0, bsp.Vec3{Z: 1000}, maxHullWork, everySolid); err != nil {
		t.Fatal(err)
	}
	if _, maxs := s.Bounds(); maxs.Z < 1200 {
		t.Errorf("bounds reach %g, want the pillar moved up by 1000", maxs.Z)
	}
}

func TestTreeCarver_RejectsTreesThatAreNotTrees(t *testing.T) {
	data := goldSrcRoom.Bytes()
	nodes := data[binary.LittleEndian.Uint32(data[4+bsp.LumpNodes*8:]):]
	// The back child of the root points back at the root.
	nodes[6], nodes[7] = 0, 0
	file, err := bsp.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	err = newTreeCarver(file, newScene()).carve(0, bsp.Vec3{}, maxHullWork, everySolid)
	if !stderrors.Is(err, bsp.ErrMalformed) || !strings.Contains(err.Error(), "reached twice") {
		t.Errorf("carve() = %v, want a node reached twice", err)
	}
}

func TestTreeCarver_StopsAtTheLimitOnWork(t *testing.T) {
	c := newTreeCarver(parseGoldSrc(t, goldSrcRoom), newScene())
	if err := c.carve(0, bsp.Vec3{}, 100, everySolid); !stderrors.Is(err, ErrTooDetailed) {
		t.Errorf("carve() = %v, want ErrTooDetailed", err)
	}
	if err := c.carve(5, bsp.Vec3{}, maxHullWork, everySolid); !stderrors.Is(err, bsp.ErrMalformed) {
		t.Errorf("carve() of a missing model = %v, want ErrMalformed", err)
	}
}
