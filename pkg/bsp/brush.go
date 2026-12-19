package bsp

func newBrush(firstSide, numSides, contents int32) Brush {
	return Brush{FirstSide: firstSide, NumSides: numSides, Contents: contents}
}

// Brush is a dbrush_t.
type Brush struct {
	FirstSide, NumSides int32
	Contents            int32
}
