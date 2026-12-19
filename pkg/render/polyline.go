package render

import "math"

// polyline is a line through points in image space.
type polyline []point

// simplify removes the stairs of a traced line: the result stays within
// tolerance of every corner it drops.
func (line polyline) simplify(tolerance float64) polyline {
	if len(line) < 3 {
		return line
	}

	keep := make([]bool, len(line))
	keep[0], keep[len(line)-1] = true, true
	stack := [][2]int{{0, len(line) - 1}}
	for len(stack) > 0 {
		a, b := stack[len(stack)-1][0], stack[len(stack)-1][1]
		stack = stack[:len(stack)-1]
		far, at := tolerance, -1
		for i := a + 1; i < b; i++ {
			if d := line[i].distance(line[a], line[b]); d > far {
				far, at = d, i
			}
		}
		if at >= 0 {
			keep[at] = true
			stack = append(stack, [2]int{a, at}, [2]int{at, b})
		}
	}

	out := line[:0:0]
	for i, p := range line {
		if keep[i] {
			out = append(out, p)
		}
	}

	return out
}

// dash cuts a line into pieces of length on with gaps of length off.
func (line polyline) dash(on, off float64) []polyline {
	var out []polyline
	piece := polyline{line[0]}
	drawing, left := true, on
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		length := math.Hypot(b.x-a.x, b.y-a.y)
		for done := 0.0; done < length; {
			step := min(left, length-done)
			done += step
			left -= step
			p := newPoint(a.x+(b.x-a.x)*done/length, a.y+(b.y-a.y)*done/length)
			if drawing {
				piece = append(piece, p)
			}
			if left > 1e-9 {
				continue
			}
			if drawing {
				out = append(out, piece)
				left = off
			} else {
				piece = polyline{p}
				left = on
			}
			drawing = !drawing
		}
	}
	if drawing && len(piece) > 1 {
		out = append(out, piece)
	}

	return out
}
