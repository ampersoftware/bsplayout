package bsptest

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestMap_BytesWritesAVersion20Header(t *testing.T) {
	data := Map{Entities: [][]string{{"classname", "worldspawn"}}, Boxes: []Box{{Maxs: Vec{1, 1, 1}}}}.Bytes()

	if string(data[:4]) != "VBSP" || binary.LittleEndian.Uint32(data[4:]) != 20 {
		t.Errorf("header = %q, version %d", data[:4], binary.LittleEndian.Uint32(data[4:]))
	}
	for i := range 64 {
		offset, length := lump(t, data, i)
		if length > 0 && (offset%4 != 0 || offset+length > len(data)) {
			t.Errorf("lump %d at %d+%d of %d bytes", i, offset, length, len(data))
		}
	}
	offset, length := lump(t, data, lumpEntities)
	if text := data[offset : offset+length]; !bytes.Contains(text, []byte(`"classname" "worldspawn"`)) || text[len(text)-1] != 0 {
		t.Errorf("entities = %q", text)
	}
}

func TestMap_BytesCompressesLumpsButNotThePak(t *testing.T) {
	m := Map{Entities: [][]string{{"classname", "worldspawn"}}, Boxes: []Box{{Maxs: Vec{1, 1, 1}}}, Pak: []byte("PK")}
	plain, packed := m.Bytes(), func() []byte { m.Compress = true; return m.Bytes() }()

	offset, _ := lump(t, packed, lumpPlanes)
	if string(packed[offset:offset+4]) != "LZMA" {
		t.Error("the planes are not compressed")
	}
	offset, length := lump(t, packed, lumpPakFile)
	if string(packed[offset:offset+length]) != "PK" {
		t.Error("the pak was changed")
	}
	if bytes.Equal(plain, packed) {
		t.Error("Compress changed nothing")
	}
}

func TestMap_BytesWritesEveryPropModelOnce(t *testing.T) {
	data := Map{
		Boxes: []Box{{Maxs: Vec{1, 1, 1}}},
		Props: []Prop{{}, {Model: "models/b.mdl"}, {}},
	}.Bytes()

	if n := bytes.Count(data, []byte(DefaultPropModel)); n != 1 {
		t.Errorf("%s is written %d times", DefaultPropModel, n)
	}
	if !bytes.Contains(data, []byte("models/b.mdl")) {
		t.Error("the second model is missing")
	}
}

func TestMap_BytesIsDeterministic(t *testing.T) {
	m := Map{
		Entities: [][]string{{"classname", "worldspawn"}},
		Boxes:    []Box{{Maxs: Vec{1, 1, 1}}, {Maxs: Vec{2, 2, 2}, Model: 1}},
		Hills:    []Hill{{Size: 64, Height: 10}},
		Props:    []Prop{{}},
		Pak:      Zip(map[string][]byte{"b": {1}, "a": {2}}),
		Compress: true,
	}
	if !bytes.Equal(m.Bytes(), m.Bytes()) {
		t.Error("two writes differ")
	}
}
