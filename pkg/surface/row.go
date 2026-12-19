package surface

func newRow(width int) row {
	return row{start: make([]uint32, width+1)}
}

// row holds the levels of one image row. Those of pixel x are
// levels[start[x]:start[x+1]].
type row struct {
	start  []uint32
	levels []Level
}
