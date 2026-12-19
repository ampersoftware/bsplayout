package bsp

func newBrushSide(plane uint16, texInfo int16, bevel bool) BrushSide {
	return BrushSide{Plane: plane, TexInfo: texInfo, Bevel: bevel}
}

// BrushSide is a dbrushside_t.
type BrushSide struct {
	Plane   uint16
	TexInfo int16
	Bevel   bool
}
