package models

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestBlob_ReadsLittleEndianFields(t *testing.T) {
	b := blob(make([]byte, 16))
	binary.LittleEndian.PutUint32(b, 0xfffffffe)
	binary.LittleEndian.PutUint32(b[4:], math.Float32bits(1))
	binary.LittleEndian.PutUint32(b[8:], math.Float32bits(-2))
	binary.LittleEndian.PutUint32(b[12:], math.Float32bits(3))
	if b.i32(0) != -2 || b.u16(0) != 0xfffe || b.vec(4) != (bsp.Vec3{X: 1, Y: -2, Z: 3}) {
		t.Error("field reads are wrong")
	}
}
