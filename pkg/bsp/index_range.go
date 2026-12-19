package bsp

func newIndexRange(first, count int32) indexRange {
	return indexRange{first: first, count: count}
}

// indexRange is a run of records that one record refers to by its first index
// and count.
type indexRange struct {
	first, count int32
}

// within reports whether the run lies inside a slice of length n.
func (r indexRange) within(n int) bool {
	return r.first >= 0 && r.count >= 0 && int64(r.first)+int64(r.count) <= int64(n)
}
