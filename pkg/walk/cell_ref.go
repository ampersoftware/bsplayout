package walk

func newCellRef(x, y, floor int32) cellRef {
	return cellRef{x: x, y: y, floor: floor}
}

// cellRef points at one floor.
type cellRef struct{ x, y, floor int32 }
