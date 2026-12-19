package geom

import (
	stderrors "errors"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/models"
)

func TestScene_ColumnGrowsABrushByTheBox(t *testing.T) {
	s := newScene()
	s.AddBrush(boxPlanes(bsp.Vec3{X: -10, Y: -10}, bsp.Vec3{X: 10, Y: 10, Z: 50}), bsp.Vec3{}, bsp.Vec3{}, 0)
	if err := s.Index(24); err != nil {
		t.Fatal(err)
	}
	if got := s.Column(nil, 0, 0, 0); len(got) != 1 || got[0] != newSpan(0, 50, 1, 0) {
		t.Errorf("Column(point) = %v", got)
	}
	if got := s.Column(nil, 30, 0, 24); len(got) != 1 {
		t.Errorf("Column(box beside it) = %v, want the grown brush", got)
	}
	if got := s.Column(nil, 30, 0, 0); len(got) != 0 {
		t.Errorf("Column(point beside it) = %v, want nothing", got)
	}
	if got := s.Column(nil, 1e6, 0, 0); got != nil {
		t.Errorf("Column(far away) = %v", got)
	}
}

func TestScene_AddBrushPlacesBrushModels(t *testing.T) {
	s := newScene()
	s.AddBrush(boxPlanes(bsp.Vec3{X: 0, Y: -1}, bsp.Vec3{X: 100, Y: 1, Z: 10}), bsp.Vec3{X: 5, Y: 5}, bsp.Vec3{Y: 90}, 0)
	mins, maxs := s.Bounds()
	if mins.Sub(bsp.Vec3{X: 4, Y: 5}).Len() > 1e-6 || maxs.Sub(bsp.Vec3{X: 6, Y: 105, Z: 10}).Len() > 1e-6 {
		t.Errorf("Bounds() = %v, %v, want the brush turned to +Y and moved", mins, maxs)
	}
}

func TestScene_DropsSolidsThatEncloseNothing(t *testing.T) {
	s := newScene()
	s.AddBrush(boxPlanes(bsp.Vec3{X: 10}, bsp.Vec3{X: 0, Y: 10, Z: 10}), bsp.Vec3{}, bsp.Vec3{}, 0)
	s.AddBrush(boxPlanes(bsp.Vec3{}, bsp.Vec3{X: 1, Y: 1, Z: 1})[:3], bsp.Vec3{}, bsp.Vec3{}, 0)
	s.AddTriangle(bsp.Vec3{}, bsp.Vec3{X: 1}, bsp.Vec3{X: 2}, 0)
	s.AddTriangle(bsp.Vec3{X: 1e5}, bsp.Vec3{X: 1e5 + 1}, bsp.Vec3{X: 1e5, Y: 1}, 0)
	if len(s.brushes) != 0 || len(s.triangles) != 0 {
		t.Errorf("%d brushes, %d triangles kept", len(s.brushes), len(s.triangles))
	}
	if err := s.Index(0); !stderrors.Is(err, ErrEmpty) {
		t.Errorf("Index() = %v, want ErrEmpty", err)
	}
}

func TestScene_WaterAndLethalVolumesDoNotWidenTheBoundsOrBlockTheBox(t *testing.T) {
	s := newScene()
	s.AddBrush(boxPlanes(bsp.Vec3{}, bsp.Vec3{X: 10, Y: 10, Z: 10}), bsp.Vec3{}, bsp.Vec3{}, 0)
	s.AddBrush(boxPlanes(bsp.Vec3{X: 20}, bsp.Vec3{X: 500, Y: 10, Z: 10}), bsp.Vec3{}, bsp.Vec3{}, Water)
	s.AddBrush(boxPlanes(bsp.Vec3{X: -500}, bsp.Vec3{X: -20, Y: 10, Z: 10}), bsp.Vec3{}, bsp.Vec3{}, Lethal)
	if _, maxs := s.Bounds(); maxs.X != 10 {
		t.Errorf("Bounds() reach %g, want 10", maxs.X)
	}
	if err := s.Index(24); err != nil {
		t.Fatal(err)
	}
	// A box at x=-10 reaches into the lethal volume, but lethal acts on the middle.
	for _, sp := range s.Column(nil, -10, 5, 24) {
		if sp.Flags&Lethal != 0 {
			t.Errorf("the lethal volume caught the edge of the box: %v", sp)
		}
	}
}

func TestScene_IndexCapsTheTileEntries(t *testing.T) {
	s := newScene()
	s.AddBrush(boxPlanes(bsp.Vec3{}, bsp.Vec3{X: 10, Y: 10, Z: 10}), bsp.Vec3{}, bsp.Vec3{}, 0)
	if err := s.Index(0); err != nil {
		t.Fatal(err)
	}
	s.tileEntryCount = maxTileEntries
	if err := s.insert(s.brushTiles, 0, bsp.Vec3{}, bsp.Vec3{X: 1, Y: 1}); !stderrors.Is(err, ErrTooDetailed) {
		t.Errorf("insert() = %v, want ErrTooDetailed", err)
	}
}

func TestScene_DensityCountsTheBusiestTile(t *testing.T) {
	s := newScene()
	for range 3 {
		s.AddBrush(boxPlanes(bsp.Vec3{}, bsp.Vec3{X: 10, Y: 10, Z: 10}), bsp.Vec3{}, bsp.Vec3{}, 0)
	}
	s.AddTriangle(bsp.Vec3{X: 500}, bsp.Vec3{X: 510}, bsp.Vec3{X: 500, Y: 10}, 0)
	if err := s.Index(0); err != nil {
		t.Fatal(err)
	}
	if got := s.Density(0, 0, 10); got != 3 {
		t.Errorf("Density() = %d, want 3", got)
	}
	if got := s.Density(-1e6, -1e6, 1); got != 0 {
		t.Errorf("Density(outside) = %d", got)
	}
}

func TestScene_AddHullOfABoxIsTheBox(t *testing.T) {
	s := newScene()
	planes := s.AddHull(models.BoxHull(bsp.Vec3{}, bsp.Vec3{X: 10, Y: 10, Z: 10}), bsp.Vec3{Z: 5}, bsp.Vec3{}, 0)
	if planes != 6 {
		t.Errorf("AddHull() took %d planes, want 6", planes)
	}
	if err := s.Index(24); err != nil {
		t.Fatal(err)
	}
	if got := s.Column(nil, 5, 5, 0); len(got) != 1 || got[0].Lo != 5 || got[0].Hi != 15 {
		t.Errorf("Column() = %v", got)
	}
	if s.AddHull(models.Hull{}, bsp.Vec3{}, bsp.Vec3{}, 0) != 0 {
		t.Error("an empty hull took planes")
	}
	if s.AddHull(models.BoxHull(bsp.Vec3{}, bsp.Vec3{X: 1, Y: 1, Z: 1}), bsp.Vec3{X: maxWorld}, bsp.Vec3{}, 0) != 0 {
		t.Error("a hull outside the world was added")
	}
}

// TestScene_AddHullMatchesItsSurface compares hulls with their own triangles. In
// a convex solid, the highest and lowest points under a box are on the surface.
func TestScene_AddHullMatchesItsSurface(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	between := func(lo, hi float64) float64 { return lo + (hi-lo)*random.Float64() }
	hits := 0
	for range 400 {
		// A wedge: a box whose top is narrower and off to one side.
		h := models.BoxHull(bsp.Vec3{X: -between(5, 60), Y: -between(5, 60)}, bsp.Vec3{X: between(5, 60), Y: between(5, 60), Z: between(5, 90)})
		scale, shift := between(0.1, 1), between(-40, 40)
		for i := 4; i < 8; i++ {
			h.Points[i].X = h.Points[i].X*scale + shift
			h.Points[i].Y *= scale
		}
		h.Triangles = [][3]int{
			{0, 2, 3}, {0, 3, 1}, {4, 5, 7}, {4, 7, 6}, {0, 1, 5}, {0, 5, 4},
			{2, 6, 7}, {2, 7, 3}, {0, 4, 6}, {0, 6, 2}, {1, 3, 7}, {1, 7, 5},
		}
		origin := bsp.Vec3{X: between(-9000, 9000), Y: between(-9000, 9000), Z: between(-900, 900)}
		angles := bsp.Vec3{X: between(-180, 180), Y: between(-180, 180), Z: between(-180, 180)}

		hull, surface := newScene(), newScene()
		hull.AddHull(h, origin, angles, 0)
		for _, f := range h.Triangles {
			p := func(i int) bsp.Vec3 { return h.Points[f[i]].Rotate(angles).Add(origin) }
			surface.AddTriangle(p(0), p(1), p(2), 0)
		}
		for _, s := range []*scene{hull, surface} {
			if err := s.Index(24); err != nil {
				t.Fatal(err)
			}
		}
		for range 50 {
			x, y, half := origin.X+between(-120, 120), origin.Y+between(-120, 120), between(1, 24)
			lo, hi := math.Inf(1), math.Inf(-1)
			for _, s := range surface.Column(nil, x, y, half) {
				lo, hi = min(lo, s.Lo), max(hi, s.Hi)
			}
			got := hull.Column(nil, x, y, half)
			if hi-lo < 0.1 {
				continue // The box only grazes the solid.
			}
			hits++
			if len(got) != 1 || math.Abs(got[0].Lo-lo) > 0.05 || math.Abs(got[0].Hi-hi) > 0.05 {
				t.Fatalf("hull gives %v, its surface %g to %g", got, lo, hi)
			}
		}
	}
	if hits < 1000 {
		t.Errorf("only %d columns hit", hits)
	}
}
