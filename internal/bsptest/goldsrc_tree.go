package bsptest

// goldSrcLeafContents are the contents of the leaves every tree shares. Leaf
// 0 is solid, as in files the GoldSrc compilers write.
var goldSrcLeafContents = [4]int32{goldSrcSolid, goldSrcEmpty, goldSrcWater, goldSrcSky}

func newGoldSrcTree() *goldSrcTree {
	return &goldSrcTree{}
}

// goldSrcTree compiles boxes into BSP trees, splitting space on their faces
// until every region lies wholly inside or outside each box.
type goldSrcTree struct {
	planes, nodes []byte
	planeCount    int
}

// build returns the child that holds the region between mins and maxs: a node
// index, or -(leaf+1).
func (t *goldSrcTree) build(boxes []Box, mins, maxs Vec) int32 {
	e := newEncoder()
	for _, b := range boxes {
		if !t.overlaps(b, mins, maxs) {
			continue
		}
		for axis := range 3 {
			for _, at := range []float32{b.Mins[axis], b.Maxs[axis]} {
				if at <= mins[axis] || at >= maxs[axis] {
					continue
				}
				normal := Vec{}
				normal[axis] = 1
				t.planes = append(t.planes, e.pack(normal, at, int32(axis))...)
				plane := t.planeCount
				t.planeCount++

				index := len(t.nodes) / 24
				t.nodes = append(t.nodes, make([]byte, 24)...)
				frontMins, backMaxs := mins, maxs
				frontMins[axis], backMaxs[axis] = at, at
				front := t.build(boxes, frontMins, maxs)
				back := t.build(boxes, mins, backMaxs)
				copy(t.nodes[index*24:], e.pack(int32(plane), int16(front), int16(back), [6]int16{}, [2]uint16{}))

				return int32(index)
			}
		}
	}

	// No face of an overlapping box is left inside, so it fills the region.
	for _, b := range boxes {
		if t.overlaps(b, mins, maxs) {
			return -t.leaf(b) - 1
		}
	}

	return -2
}

// overlaps reports whether a box shares volume with a region.
func (t *goldSrcTree) overlaps(b Box, mins, maxs Vec) bool {
	for axis := range 3 {
		if b.Mins[axis] >= maxs[axis] || b.Maxs[axis] <= mins[axis] {
			return false
		}
	}

	return true
}

// leaf returns the shared leaf of a box's contents.
func (t *goldSrcTree) leaf(b Box) int32 {
	switch {
	case b.Sky:
		return 3
	case b.Contents == Water:
		return 2
	}

	return 0
}

// leafs returns the leaf lump.
func (t *goldSrcTree) leafs() []byte {
	e := newEncoder()
	var out []byte
	for _, c := range goldSrcLeafContents {
		out = append(out, e.pack(c, int32(-1), [6]int16{}, [2]uint16{}, [4]uint8{})...)
	}

	return out
}
