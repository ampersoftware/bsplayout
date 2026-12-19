package walk

func newArea(x0, y0, x1, y1 int) Area {
	return Area{X0: x0, Y0: y0, X1: x1, Y1: y1}
}

// Area is a range of cells, ends included. An empty area has X1 < X0.
type Area struct{ X0, Y0, X1, Y1 int }

// Empty reports whether the area holds no cell.
func (a Area) Empty() bool { return a.X1 < a.X0 || a.Y1 < a.Y0 }
