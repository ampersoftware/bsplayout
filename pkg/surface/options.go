package surface

// Options adjusts the sampling.
type Options struct {
	// Unit is the world size of a pixel.
	Unit float64
	// Margin is the empty space around the reachable area, in units.
	Margin float64
}
