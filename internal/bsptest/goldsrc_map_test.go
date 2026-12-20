package bsptest

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestGoldSrcMap_BytesWritesAVersion30Header(t *testing.T) {
	data := GoldSrcMap{
		Entities: [][]string{{"classname", "worldspawn"}},
		Boxes:    []Box{{Mins: Vec{0, 0, 0}, Maxs: Vec{64, 64, 16}}, {Maxs: Vec{8, 8, 8}, Model: 1}},
	}.Bytes()
	if v := binary.LittleEndian.Uint32(data); v != goldSrcVersion {
		t.Fatalf("version = %d", v)
	}
	lump := func(i int) []byte {
		offset, length := binary.LittleEndian.Uint32(data[4+i*8:]), binary.LittleEndian.Uint32(data[8+i*8:])

		return data[offset : offset+length]
	}
	if !bytes.Contains(lump(0), []byte(`"classname" "worldspawn"`)) {
		t.Errorf("entities = %q", lump(0))
	}
	if n := len(lump(goldSrcModels)); n != 2*64 {
		t.Errorf("model lump has %d bytes, want two models", n)
	}
	if n := len(lump(goldSrcLeafs)); n != len(goldSrcLeafContents)*28 {
		t.Errorf("leaf lump has %d bytes", n)
	}
	// Each box face splits space once in its own model's tree.
	if planes, nodes := len(lump(goldSrcPlanes))/20, len(lump(goldSrcNodes))/24; planes != 12 || nodes != 12 {
		t.Errorf("%d planes, %d nodes, want 12 of each", planes, nodes)
	}
}

func TestGoldSrcMap_BytesIsDeterministic(t *testing.T) {
	m := GoldSrcMap{Boxes: []Box{{Maxs: Vec{8, 8, 8}}, {Mins: Vec{4, 4, 4}, Maxs: Vec{16, 16, 16}, Contents: Water}}}
	if !bytes.Equal(m.Bytes(), m.Bytes()) {
		t.Error("two writes differ")
	}
}
