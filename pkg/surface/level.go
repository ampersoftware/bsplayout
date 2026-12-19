package surface

// Level is one floor in a pixel.
type Level struct {
	Z float32
	// Depth is how far the floor is under water, 0 when dry.
	Depth float32
	Edges [4]Edge
	// Hidden is set when the surface itself draws nothing, such as a clip
	// brush standing in for a prop.
	Hidden bool
}
