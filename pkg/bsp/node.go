package bsp

func newNode(front, back int32) Node {
	return Node{Children: [2]int32{front, back}}
}

// Node is the part of dnode_t needed to walk the tree. Negative children are
// -(leaf+1).
type Node struct{ Children [2]int32 }
