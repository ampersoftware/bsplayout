package bsptest

import (
	"encoding/binary"
	"testing"
)

// lump returns the offset and length of lump i of a written map.
func lump(t *testing.T, data []byte, i int) (offset, length int) {
	t.Helper()
	at := 8 + i*16

	return int(binary.LittleEndian.Uint32(data[at:])), int(binary.LittleEndian.Uint32(data[at+4:]))
}
