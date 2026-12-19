package render

const (
	goRight uint8 = 1 << iota
	goDown
)

// steps are the corner offsets of the directions right, down, left and up.
var steps = [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

func newEdgeSet(w, h int) *edgeSet {
	return &edgeSet{w: w + 1, h: h + 1, bits: make([]uint8, (w+1)*(h+1))}
}

// edgeSet collects the pixel borders that a kind of line follows. Each lattice
// corner stores whether the border to its right and the one below are set.
type edgeSet struct {
	w, h int
	bits []uint8
}

// addBetween adds the border between a pixel and the one to its right or below.
func (e *edgeSet) addBetween(x, y int, below bool) {
	if below {
		e.bits[(y+1)*e.w+x] |= goRight
	} else {
		e.bits[y*e.w+x+1] |= goDown
	}
}

// locate finds the border that leaves a corner in direction d (0 right, 1 down,
// 2 left, 3 up).
func (e *edgeSet) locate(x, y, d int) (index int, bit uint8, ok bool) {
	switch d {
	case 0:
		bit = goRight
	case 1:
		bit = goDown
	case 2:
		x, bit = x-1, goRight
	default:
		y, bit = y-1, goDown
	}
	if x < 0 || y < 0 || x >= e.w || y >= e.h {
		return 0, 0, false
	}

	return y*e.w + x, bit, true
}

// has reports whether the border that leaves a corner in direction d is set.
func (e *edgeSet) has(x, y, d int) bool {
	i, bit, ok := e.locate(x, y, d)

	return ok && e.bits[i]&bit != 0
}

// degree counts the borders that meet at a corner.
func (e *edgeSet) degree(x, y int) int {
	n := 0
	for d := range 4 {
		if e.has(x, y, d) {
			n++
		}
	}

	return n
}

// trace consumes the set and returns its lines. Lines run between junctions and
// ends; what is left after that are closed loops.
func (e *edgeSet) trace() []polyline {
	var lines []polyline
	for _, loops := range [2]bool{false, true} {
		for y := range e.h {
			for x := range e.w {
				for d := range 4 {
					if e.has(x, y, d) && (loops || e.degree(x, y) != 2) {
						lines = append(lines, e.follow(x, y, d))
					}
				}
			}
		}
	}

	return lines
}

// follow walks from a corner until the line ends, removing what it passes.
func (e *edgeSet) follow(x, y, d int) polyline {
	line := polyline{newPoint(float64(x), float64(y))}
	for {
		// The junctions were there before this line was taken out, so count
		// the border just walked as well.
		i, bit, _ := e.locate(x, y, d)
		e.bits[i] &^= bit
		x, y = x+steps[d][0], y+steps[d][1]
		line = append(line, newPoint(float64(x), float64(y)))
		if e.degree(x, y) != 1 {
			return line
		}
		for next := range 4 {
			if e.has(x, y, next) {
				d = next

				break
			}
		}
	}
}
