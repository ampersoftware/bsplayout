package bsp

func newNode(plane, front, back int32) Node {
	return Node{Plane: plane, Children: [2]int32{front, back}}
}

// Node is the part of dnode_t needed to walk the tree. Negative children are
// -(leaf+1). Points on the front side of the plane, where the normal points,
// belong to the first child.
type Node struct {
	Plane    int32
	Children [2]int32
}
