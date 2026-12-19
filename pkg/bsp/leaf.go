package bsp

func newLeaf(firstLeafBrush, numLeafBrushes uint16) Leaf {
	return Leaf{FirstLeafBrush: firstLeafBrush, NumLeafBrushes: numLeafBrushes}
}

// Leaf is the part of dleaf_t needed to collect brushes.
type Leaf struct {
	FirstLeafBrush, NumLeafBrushes uint16
}
