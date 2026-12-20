package bsp

func newLeaf(contents int32, firstLeafBrush, numLeafBrushes uint16) Leaf {
	return Leaf{Contents: contents, FirstLeafBrush: firstLeafBrush, NumLeafBrushes: numLeafBrushes}
}

// Leaf is the part of dleaf_t needed to collect brushes. Contents holds Contents
// flags in a Source map and one of the GoldSrcContents values in a GoldSrc map,
// whose leaves refer to no brushes.
type Leaf struct {
	Contents                       int32
	FirstLeafBrush, NumLeafBrushes uint16
}
