package surface

import (
	"math"
	"slices"

	"github.com/ampersoftware/bsplayout/pkg/geom"
)

const (
	// mergeGap closes slits between solids that nobody could see into.
	mergeGap = 4.0
	// above is how far a surface may stick out over the feet resting on it.
	above = 1.5
	// wallLow and wallHigh bound the part of the body that must be blocked by
	// something visible for an edge to count as a wall.
	wallLow, wallHigh = 24.0, 60.0
	// clipGap is how far a wall may stand behind the clip brush in front of it.
	clipGap = 32.0
)

func newSampler(b *builder) *sampler {
	return &sampler{builder: b}
}

// sampler is one worker's scratch space.
type sampler struct {
	*builder

	spans []geom.Span
	// seen and all are the tops of the visible solids and of all solids.
	seen, all []float64
}

// sample appends the reachable floors of a pixel, lowest first.
func (s *sampler) sample(out []Level, px, py int) []Level {
	wx, wy := s.out.Center(px, py)
	cx, cy := s.grid.CellAt(wx, wy)
	if !s.isNear(cx, cy) {
		return out
	}

	s.spans = s.scene.Column(s.spans[:0], wx, wy, 0)
	slices.SortFunc(s.spans, func(a, b geom.Span) int {
		switch {
		case a.Lo < b.Lo:
			return -1
		case a.Lo > b.Lo:
			return 1
		}

		return 0
	})
	s.seen = s.tops(s.seen[:0], geom.Invisible|geom.Water|geom.Lethal)
	s.all = s.tops(s.all[:0], geom.Water|geom.Lethal)

	first := len(out)
	r := s.cellRadius()
	for gy := cy - r; gy <= cy+r; gy++ {
		for gx := cx - r; gx <= cx+r; gx++ {
			fx, fy := s.grid.Center(gx, gy)
			dx, dy := math.Abs(fx-wx), math.Abs(fy-wy)
			if dx > s.window || dy > s.window {
				continue
			}
			floors := s.grid.Floors(gx, gy)
			for i := range floors {
				f := &floors[i]
				if !f.Reached() {
					continue
				}
				// On a slope the box rests on its uphill edge, so the ground
				// under the pixel can be lower than the feet by the slope
				// across the box and on to the pixel.
				slope := math.Sqrt(max(0, 1-float64(f.NZ*f.NZ))) / float64(f.NZ)
				low := float64(f.Z) - StepHeight - slope*math.Sqrt2*(s.grid.Half()+max(dx, dy))
				high := float64(f.Z) + above

				if z, ok := s.highest(s.seen, low, high); ok {
					out = s.addLevel(out, first, z, false)
				} else if hiddenZ, hiddenOK := s.highest(s.all, low, high); hiddenOK {
					out = s.addLevel(out, first, hiddenZ, true)
				}
			}
		}
	}

	slices.SortFunc(out[first:], func(a, b Level) int {
		switch {
		case a.Z < b.Z:
			return -1
		case a.Z > b.Z:
			return 1
		}

		return 0
	})
	out = s.dropBuried(out, first, float32(s.grid.Player().DuckHeight))
	for i := first; i < len(out); i++ {
		for _, w := range s.spans {
			if w.Flags&geom.Water != 0 && w.Lo <= float64(out[i].Z)+StepHeight {
				out[i].Depth = max(out[i].Depth, float32(w.Hi)-out[i].Z)
			}
		}
	}

	return out
}

// dropBuried removes floors of out[first:] that have the next one so close above
// that nobody fits in between, ducked to the given height. They are solids just
// under the surface, such as the brushes below terrain.
func (s *sampler) dropBuried(out []Level, first int, duck float32) []Level {
	kept := first
	for i := first; i < len(out); i++ {
		if i+1 < len(out) && out[i+1].Z-out[i].Z < duck {
			continue
		}
		out[kept] = out[i]
		kept++
	}

	return out[:kept]
}

// tops merges the sorted spans without the skipped flags and returns the height
// of every top.
func (s *sampler) tops(out []float64, skip geom.Flags) []float64 {
	top := math.Inf(-1)
	for _, sp := range s.spans {
		if sp.Flags&skip != 0 {
			continue
		}
		if sp.Lo > top+mergeGap && !math.IsInf(top, -1) {
			out = append(out, top)
		}
		top = max(top, sp.Hi)
	}
	if !math.IsInf(top, -1) {
		out = append(out, top)
	}

	return out
}

// highest returns the highest value within bounds.
func (s *sampler) highest(tops []float64, low, high float64) (float64, bool) {
	for i := len(tops) - 1; i >= 0; i-- {
		if tops[i] <= high {
			return tops[i], tops[i] >= low
		}
	}

	return 0, false
}

// addLevel adds a floor to out[first:] unless it is already there.
func (s *sampler) addLevel(out []Level, first int, z float64, hidden bool) []Level {
	for i := first; i < len(out); i++ {
		if out[i].Z == float32(z) {
			out[i].Hidden = out[i].Hidden && hidden

			return out
		}
	}

	return append(out, Level{Z: float32(z), Hidden: hidden})
}

// classify fills in the edges of a pixel's levels.
func (s *sampler) classify(px, py int) {
	levels := s.out.Levels(px, py)
	for i := range levels {
		l := &levels[i]
		for side, d := range Offsets {
			switch {
			case s.wallAt(px, py, d, l.Z):
				l.Edges[side] = Wall
			case s.out.Near(px+d[0], py+d[1], l.Z) == nil:
				l.Edges[side] = Drop
				if !s.dropsOff(px+d[0], py+d[1], l.Z) && s.wallBehind(px, py, d, l.Z) {
					l.Edges[side] = Wall
				}
			}
		}
	}
}

// wallAt reports whether something visible stands between a pixel and the next.
// Looking at the strip between both centres also finds fences thinner than a pixel.
func (s *sampler) wallAt(px, py int, d [2]int, z float32) bool {
	wx, wy := s.out.Center(px, py)
	step := s.out.unit / 2
	s.spans = s.scene.Column(s.spans[:0], wx+float64(d[0])*step, wy-float64(d[1])*step, step)

	return s.blocked(float64(z)+wallLow, float64(z)+wallHigh)
}

// dropsOff reports whether a pixel has a reachable floor further down.
func (s *sampler) dropsOff(px, py int, z float32) bool {
	levels := s.out.Levels(px, py)

	return len(levels) > 0 && levels[0].Z < z
}

// wallBehind looks for a visible wall just past the end of a floor. Mappers
// smooth out walls with clip brushes, which stop players a little before them.
func (s *sampler) wallBehind(px, py int, d [2]int, z float32) bool {
	for n := 1; float64(n)*s.out.unit <= clipGap; n++ {
		if s.wallAt(px+d[0]*n, py+d[1]*n, d, z) {
			return true
		}
	}

	return false
}

// blocked reports whether something visible covers most of a height range.
func (s *sampler) blocked(low, high float64) bool {
	covered := 0.0
	for _, sp := range s.spans {
		if sp.Flags == 0 {
			covered = max(covered, min(sp.Hi, high)-max(sp.Lo, low))
		}
	}

	return covered >= (high-low)/2
}
