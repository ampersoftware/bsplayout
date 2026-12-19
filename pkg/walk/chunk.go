package walk

func newChunk(cells int) *chunk {
	return &chunk{start: make([]uint32, 1, cells+1)}
}

// chunk holds the floors of a square of cells, lowest first within a cell.
// The floors of cell i are floors[start[i]:start[i+1]].
type chunk struct {
	start  []uint32
	floors []Floor
}
