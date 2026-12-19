package bsptest

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"testing"

	"github.com/ulikunitz/xz/lzma"
)

func TestCompress_WritesValvesHeaderAroundAnLZMAStream(t *testing.T) {
	data := bytes.Repeat([]byte("layout"), 100)

	packed := Compress(data)

	if string(packed[:4]) != "LZMA" || binary.LittleEndian.Uint32(packed[4:]) != uint32(len(data)) {
		t.Fatalf("header = %q, size %d", packed[:4], binary.LittleEndian.Uint32(packed[4:]))
	}
	if int(binary.LittleEndian.Uint32(packed[8:])) != len(packed)-17 {
		t.Errorf("compressed size = %d, want %d", binary.LittleEndian.Uint32(packed[8:]), len(packed)-17)
	}
	// Rebuild the standard header: properties, then the 64-bit size.
	std := append(append(bytes.Clone(packed[12:17]), binary.LittleEndian.AppendUint64(nil, uint64(len(data)))...), packed[17:]...)
	r, err := lzma.NewReader(bytes.NewReader(std))
	if err != nil {
		t.Fatal(err)
	}
	if got, readErr := io.ReadAll(r); readErr != nil || !bytes.Equal(got, data) {
		t.Errorf("unpacked %d bytes, %v", len(got), readErr)
	}
}

func TestZip_WritesSortedLZMAEntries(t *testing.T) {
	data := Zip(map[string][]byte{"models/b.mdl": {1}, "models/a.mdl": {2}})

	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.File) != 2 || r.File[0].Name != "models/a.mdl" || r.File[1].Name != "models/b.mdl" {
		t.Fatalf("entries = %v", r.File)
	}
	if r.File[0].Method != 14 {
		t.Errorf("method = %d, want LZMA", r.File[0].Method)
	}
	if !bytes.Equal(Zip(map[string][]byte{"x": {1}, "y": {2}}), Zip(map[string][]byte{"y": {2}, "x": {1}})) {
		t.Error("the order of the map changes the zip")
	}
}

func TestMDL_WritesTheBoundsAndTheSolidFlag(t *testing.T) {
	data := MDL(Vec{-1, -2, -3}, Vec{4, 5, 6})

	if string(data[:4]) != "IDST" || binary.LittleEndian.Uint32(data[4:]) != 48 {
		t.Errorf("header = %q, version %d", data[:4], binary.LittleEndian.Uint32(data[4:]))
	}
	// The hull bounds start at 104, the flags at 332 (studio.h).
	if got := math.Float32frombits(binary.LittleEndian.Uint32(data[104+4:])); got != -2 {
		t.Errorf("mins.y = %v", got)
	}
	if binary.LittleEndian.Uint32(data[332:]) == 0 {
		t.Error("the solid flag is missing")
	}
}

func TestPHY_GrowsWithEveryBox(t *testing.T) {
	one, two := PHY(Box{Maxs: Vec{1, 1, 1}}), PHY(Box{Maxs: Vec{1, 1, 1}}, Box{Mins: Vec{2, 2, 2}, Maxs: Vec{3, 3, 3}})

	if len(one) == 0 || len(two) <= len(one) {
		t.Errorf("sizes = %d, %d", len(one), len(two))
	}
	if binary.LittleEndian.Uint32(one[4:]) != 0 || binary.LittleEndian.Uint32(one[8:]) != 1 {
		t.Errorf("header = %v, want one solid", one[:16])
	}
}
