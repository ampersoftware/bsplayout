package layout

import "math"

// coordinate is a value written to layout.json.
type coordinate float64

// rounded returns the value to a thousandth.
func (c coordinate) rounded() float64 {
	// Adding zero turns a negative zero into a plain one.
	return math.Round(float64(c)*1000)/1000 + 0
}
