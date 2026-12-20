package bsptest

import (
	"encoding/binary"
	"strings"
)

// GoldSrcMap describes a version 30 file to write. Its boxes are compiled into
// the point hull BSP tree of their model, the only collision GoldSrc keeps.
type GoldSrcMap struct {
	// Entities are lists of alternating keys and values.
	Entities [][]string
	// Boxes may be Solid, Water or Sky. Where boxes overlap, the first wins.
	Boxes []Box
}

// Bytes returns the file.
func (m GoldSrcMap) Bytes() []byte {
	var lumps [goldSrcLumpCount][]byte
	e := newEncoder()

	var text strings.Builder
	for _, entity := range m.Entities {
		text.WriteString("{\n")
		for i := 0; i+1 < len(entity); i += 2 {
			text.WriteString(`"` + entity[i] + `" "` + entity[i+1] + "\"\n")
		}
		text.WriteString("}\n")
	}
	lumps[0] = append([]byte(text.String()), 0)

	models := 1
	for _, b := range m.Boxes {
		models = max(models, b.Model+1)
	}
	tree := newGoldSrcTree()
	for model := range models {
		var boxes []Box
		mins, maxs := Vec{}, Vec{}
		for _, b := range m.Boxes {
			if b.Model != model {
				continue
			}
			if len(boxes) == 0 {
				mins, maxs = b.Mins, b.Maxs
			}
			for axis := range 3 {
				mins[axis], maxs[axis] = min(mins[axis], b.Mins[axis]), max(maxs[axis], b.Maxs[axis])
			}
			boxes = append(boxes, b)
		}
		// The region starts a unit outside the boxes, so that every face of
		// them splits it.
		head := tree.build(boxes, Vec{mins[0] - 1, mins[1] - 1, mins[2] - 1}, Vec{maxs[0] + 1, maxs[1] + 1, maxs[2] + 1})
		lumps[goldSrcModels] = append(lumps[goldSrcModels], e.pack(mins, maxs, Vec{}, [4]int32{head}, [3]int32{})...)
	}
	lumps[goldSrcPlanes], lumps[goldSrcNodes], lumps[goldSrcLeafs] = tree.planes, tree.nodes, tree.leafs()

	out := make([]byte, 4+goldSrcLumpCount*8)
	binary.LittleEndian.PutUint32(out, goldSrcVersion)
	for i, data := range lumps {
		out = append(out, make([]byte, -len(out)&3)...)
		copy(out[4+i*8:], e.pack(int32(len(out)), int32(len(data))))
		out = append(out, data...)
	}

	return out
}
