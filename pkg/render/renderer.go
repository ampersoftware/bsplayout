package render

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/ampersoftware/bsplayout/pkg/support"
	"github.com/ampersoftware/bsplayout/pkg/surface"
)

func newRenderer(m surface.Map) *renderer {
	return &renderer{m: m, img: image.NewNRGBA(image.Rect(0, 0, m.Width(), m.Height()))}
}

// renderer carries the state of one Draw call.
type renderer struct {
	m      surface.Map
	img    *image.NRGBA
	lo, hi float64
}

// draw renders the top floor of every pixel, with dashed outlines for the
// floors it covers.
func (r *renderer) draw() *image.NRGBA {
	r.heightRange()
	support.Parallel(r.m.Height(), func() func(y int) { return r.fillRow })
	r.fillThinWalls()

	stairs, hidden, ledges, borders, walls := r.collect()
	r.lines(stairs, stairWidth, stairColor, false)
	r.lines(hidden, hiddenWidth, hiddenColor, true)
	r.lines(borders, borderWidth, borderColor, false)
	r.lines(ledges, ledgeWidth, ledgeColor, false)
	r.lines(walls, wallWidth, wallColor, false)

	return r.img
}

// heightRange picks the heights that get the darkest and lightest shade. The
// outermost percent is clipped so that one deep pit does not flatten the rest.
func (r *renderer) heightRange() {
	var heights []float32
	for y := 0; y < r.m.Height(); y += 2 {
		for x := 0; x < r.m.Width(); x += 2 {
			if l := r.m.Top(x, y); l != nil {
				heights = append(heights, l.Z)
			}
		}
	}
	if len(heights) == 0 {
		return
	}
	slices.Sort(heights)
	r.lo, r.hi = float64(heights[len(heights)/100]), float64(heights[len(heights)-1-len(heights)/100])

	if grow := minRange - (r.hi - r.lo); grow > 0 {
		r.lo, r.hi = r.lo-grow/2, r.hi+grow/2
	}
}

// fillRow paints the floors of one row.
func (r *renderer) fillRow(y int) {
	for x := range r.m.Width() {
		l := r.m.Top(x, y)
		if l == nil {
			continue
		}

		t := min(1, max(0, (float64(l.Z)-r.lo)/(r.hi-r.lo)))
		c := lowColor.mix(midColor, t*2)
		if t > 0.5 {
			c = midColor.mix(highColor, t*2-1)
		}
		if l.Depth > 0 {
			c = c.mix(waterColor, min(0.85, 0.45+float64(l.Depth)/300))
		}
		r.img.SetNRGBA(x, y, c.lit(r.light(x, y, l)*r.shadow(x, y, l)))
	}
}

// light shades slopes as if lit from the north-west.
func (r *renderer) light(x, y int, l *surface.Level) float64 {
	slope := func(dx, dy int) float64 {
		a, b := r.m.Near(x-dx, y-dy, l.Z), r.m.Near(x+dx, y+dy, l.Z)
		if a == nil || b == nil || math.Abs(float64(b.Z-a.Z)) > 2*stairStep {
			return 0
		}

		return float64(b.Z-a.Z) / (4 * r.m.Unit())
	}

	return 1 + 0.35*min(1, max(-1, slope(2, 0)+slope(0, 2)))
}

// shadow darkens the ground south-east of something higher.
func (r *renderer) shadow(x, y int, l *surface.Level) float64 {
	n := int(shadowLength / r.m.Unit())
	for k := 1; k <= n; k++ {
		if o := r.m.Top(x-k, y-k); o != nil && o.Z > l.Z+surface.StepHeight {
			return 1 - 0.32*(1-float64(k-1)/float64(n))
		}
	}

	return 1
}

// fillThinWalls paints gaps that have a wall on both sides, so that a thin wall
// is one solid bar and not two lines.
func (r *renderer) fillThinWalls() {
	limit := int(thinWall / r.m.Unit())
	scan := func(x, y int, forward, back surface.Side) {
		l := r.m.Top(x, y)
		if l == nil || l.Edges[forward] != surface.Wall {
			return
		}
		d := surface.Offsets[forward]
		for n := 1; n <= limit+1; n++ {
			o := r.m.Top(x+d[0]*n, y+d[1]*n)
			if o == nil {
				continue
			}
			if o.Edges[back] == surface.Wall {
				for i := 1; i < n; i++ {
					r.img.SetNRGBA(x+d[0]*i, y+d[1]*i, wallColor)
				}
			}

			return
		}
	}
	for y := range r.m.Height() {
		for x := range r.m.Width() {
			scan(x, y, surface.Right, surface.Left)
			scan(x, y, surface.Down, surface.Up)
		}
	}
}

// collect sorts the pixel borders by the kind of line to draw on them.
func (r *renderer) collect() (stairs, hidden, ledges, borders, walls *edgeSet) {
	m := r.m
	w, h := m.Width(), m.Height()
	stairs, hidden = newEdgeSet(w, h), newEdgeSet(w, h)
	ledges, borders, walls = newEdgeSet(w, h), newEdgeSet(w, h), newEdgeSet(w, h)

	between := func(x, y int, side, back surface.Side) {
		nx, ny := x+surface.Offsets[side][0], y+surface.Offsets[side][1]
		below := side == surface.Down
		a, b := m.Top(x, y), m.Top(nx, ny)
		switch {
		case a == nil && b == nil:
			return
		case a == nil || b == nil:
			l, s := a, side
			if a == nil {
				l, s = b, back
			}
			if l.Edges[s] == surface.Wall {
				walls.addBetween(x, y, below)
			} else {
				borders.addBetween(x, y, below)
			}
		default:
			diff := math.Abs(float64(a.Z - b.Z))
			switch {
			case a.Edges[side] == surface.Wall && b.Edges[back] == surface.Wall:
				walls.addBetween(x, y, below)
			case diff > surface.StepHeight:
				ledges.addBetween(x, y, below)
			case diff > stairStep:
				stairs.addBetween(x, y, below)
			}
		}

		if r.covered(m.Levels(x, y), side) || r.covered(m.Levels(nx, ny), back) {
			hidden.addBetween(x, y, below)
		}
	}
	for y := range h {
		for x := range w {
			if x+1 < w {
				between(x, y, surface.Right, surface.Left)
			}
			if y+1 < h {
				between(x, y, surface.Down, surface.Up)
			}
		}
	}

	return stairs, hidden, ledges, borders, walls
}

// covered reports whether a floor below the top one ends on the given side.
func (r *renderer) covered(levels []surface.Level, side surface.Side) bool {
	for i := 0; i+1 < len(levels); i++ {
		if levels[i].Edges[side] != surface.Open {
			return true
		}
	}

	return false
}

// lines draws an edge set in one colour.
func (r *renderer) lines(set *edgeSet, width float64, c color.NRGBA, dashed bool) {
	stencil := newMask(r.m.Width(), r.m.Height())
	for _, line := range set.trace() {
		if dashed && float64(len(line)) < minDashed {
			continue
		}
		line = line.simplify(lineTolerance)
		if !dashed {
			stencil.stroke(line, width)

			continue
		}
		for _, piece := range line.dash(dashOn, dashOff) {
			stencil.stroke(piece, width)
		}
	}
	stencil.paint(r.img, c, true)
}
