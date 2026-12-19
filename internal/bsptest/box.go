package bsptest

// Box is an axis-aligned brush.
type Box struct {
	Mins, Maxs Vec
	// Contents defaults to Solid.
	Contents int32
	Sky      bool
	// Model is the brush model the box belongs to. 0 is the world.
	Model int
}
