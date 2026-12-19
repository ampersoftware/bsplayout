package bsp

func newDispFace(firstEdge int32, numEdges int16) dispFace {
	return dispFace{firstEdge: firstEdge, numEdges: numEdges}
}

// dispFace is the part of dface_t needed to find a displacement's base quad.
type dispFace struct {
	firstEdge int32
	numEdges  int16
}
