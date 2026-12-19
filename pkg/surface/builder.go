package surface

import (
	"fmt"
	"math"
	"slices"

	"github.com/ampersoftware/bsplayout/pkg/geom"
	"github.com/ampersoftware/bsplayout/pkg/support"
	"github.com/ampersoftware/bsplayout/pkg/walk"
)

// maxPixels caps the image size.
const maxPixels = 100 << 20

func newBuilder(scene geom.Scene, grid walk.Grid) *builder {
	return &builder{scene: scene, grid: grid, window: grid.Half() + grid.Cell()}
}

// builder carries the inputs of one Build call.
type builder struct {
	scene geom.Scene
	grid  walk.Grid
	out   *levelMap
	// near marks the cells of area with a reached floor close enough to matter.
	near []bool
	area walk.Area
	// window is how far from a cell's centre its player covers the floor.
	window float64
}

// build samples every pixel and then classifies its edges.
func (b *builder) build(options Options) (*levelMap, error) {
	if err := b.frame(options); err != nil {
		return nil, err
	}
	b.markNear()

	m := b.out
	support.Parallel(m.height, func() func(y int) {
		s := newSampler(b)

		return func(y int) {
			r := newRow(m.width)
			for x := range m.width {
				r.levels = s.sample(r.levels, x, y)
				r.start[x+1] = uint32(len(r.levels))
			}
			r.levels = slices.Clip(r.levels)
			m.rows[y] = r
		}
	})
	support.Parallel(m.height, func() func(y int) {
		s := newSampler(b)

		return func(y int) {
			for x := range m.width {
				s.classify(x, y)
			}
		}
	})

	return m, nil
}

// frame sizes the image around the reached cells.
func (b *builder) frame(options Options) error {
	g := b.grid
	b.area = g.Reached()
	if b.area.Empty() {
		return ErrNothingReached
	}

	unit, pad := options.Unit, options.Margin+b.window
	minX, minY := g.Center(b.area.X0, b.area.Y0)
	maxX, maxY := g.Center(b.area.X1, b.area.Y1)
	left, right := math.Floor((minX-pad)/unit), math.Ceil((maxX+pad)/unit)
	bottom, top := math.Floor((minY-pad)/unit), math.Ceil((maxY+pad)/unit)
	if (right-left)*(top-bottom) > maxPixels {
		return fmt.Errorf("%w: a %.0fx%.0f image exceeds %d pixels, raise units_per_pixel", ErrTooLarge, right-left, top-bottom, maxPixels)
	}
	b.out = newLevelMap(unit, left*unit, top*unit, int(right-left), int(top-bottom))

	return nil
}

// markNear spreads the reached cells by the window, one axis at a time.
func (b *builder) markNear() {
	r := b.cellRadius()
	b.area = walk.Area{X0: b.area.X0 - r, Y0: b.area.Y0 - r, X1: b.area.X1 + r, Y1: b.area.Y1 + r}
	w, h := b.area.X1-b.area.X0+1, b.area.Y1-b.area.Y0+1
	wide := make([]bool, w*h)
	for y := range h {
		for x := range w {
			floors := b.grid.Floors(b.area.X0+x, b.area.Y0+y)
			if !slices.ContainsFunc(floors, func(f walk.Floor) bool { return f.Reached() }) {
				continue
			}
			for dx := max(0, x-r); dx <= min(w-1, x+r); dx++ {
				wide[y*w+dx] = true
			}
		}
	}
	b.near = make([]bool, len(wide))
	for y := range h {
		for x := range w {
			if wide[y*w+x] {
				for dy := max(0, y-r); dy <= min(h-1, y+r); dy++ {
					b.near[dy*w+x] = true
				}
			}
		}
	}
}

// isNear looks up a cell in near.
func (b *builder) isNear(x, y int) bool {
	a := b.area

	return x >= a.X0 && y >= a.Y0 && x <= a.X1 && y <= a.Y1 && b.near[(y-a.Y0)*(a.X1-a.X0+1)+x-a.X0]
}

// cellRadius returns how many cells around a pixel can cover it.
func (b *builder) cellRadius() int { return int(math.Ceil(b.window/b.grid.Cell() + 0.5)) }
