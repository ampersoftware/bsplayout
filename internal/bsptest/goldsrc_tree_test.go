package bsptest

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestGoldSrcTree_BuildSortsPointsIntoTheLeafOfTheirBox(t *testing.T) {
	tree := newGoldSrcTree()
	boxes := []Box{
		{Mins: Vec{0, 0, 0}, Maxs: Vec{10, 10, 10}},
		{Mins: Vec{5, 5, 5}, Maxs: Vec{20, 20, 20}, Contents: Water},
		{Mins: Vec{30, 0, 0}, Maxs: Vec{40, 10, 10}, Sky: true},
	}
	head := tree.build(boxes, Vec{-1, -1, -1}, Vec{41, 21, 21})

	// leafAt walks the tree from the head as the engine does.
	leafAt := func(p Vec) int32 {
		n := head
		for n >= 0 {
			node := tree.nodes[n*24:]
			plane := tree.planes[binary.LittleEndian.Uint32(node)*20:]
			axis, dist := binary.LittleEndian.Uint32(plane[16:]), math.Float32frombits(binary.LittleEndian.Uint32(plane[12:]))
			side := 0
			if p[axis] < dist {
				side = 1
			}
			n = int32(int16(binary.LittleEndian.Uint16(node[4+side*2:])))
		}

		return goldSrcLeafContents[-n-1]
	}
	for p, want := range map[Vec]int32{
		{1, 1, 1}: goldSrcSolid, {8, 8, 8}: goldSrcSolid, {15, 15, 15}: goldSrcWater, {35, 5, 5}: goldSrcSky,
		{25, 5, 5}: goldSrcEmpty, {-5, -5, -5}: goldSrcEmpty,
	} {
		if got := leafAt(p); got != want {
			t.Errorf("leaf at %v = %d, want %d", p, got, want)
		}
	}
}
