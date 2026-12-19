package models

import (
	"encoding/binary"
	"math"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// blob reads little-endian fields of model files. Callers check the length.
type blob []byte

// i32 reads an int32.
func (b blob) i32(off int) int32 { return int32(binary.LittleEndian.Uint32(b[off:])) }

// u16 reads a uint16.
func (b blob) u16(off int) uint16 { return binary.LittleEndian.Uint16(b[off:]) }

// vec reads three float32s.
func (b blob) vec(off int) bsp.Vec3 {
	f := func(i int) float64 { return float64(math.Float32frombits(binary.LittleEndian.Uint32(b[off+i:]))) }

	return bsp.Vec3{X: f(0), Y: f(4), Z: f(8)}
}
