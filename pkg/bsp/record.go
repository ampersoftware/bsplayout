package bsp

import (
	"encoding/binary"
	"fmt"
	"math"
)

// record is one fixed-size struct. Offsets passed to its methods are constants
// within the size that records guarantees.
type record []byte

// records splits lump data into fixed-size structs and decodes each with fn.
// It is a function as Go methods cannot take type parameters.
func records[T any](data []byte, name string, size int, fn func(r record) (T, error)) ([]T, error) {
	if len(data)%size != 0 {
		return nil, fmt.Errorf("%s lump: length %d is not a multiple of %d", name, len(data), size)
	}

	out := make([]T, 0, len(data)/size)
	for i := 0; i < len(data); i += size {
		v, err := fn(record(data[i : i+size]))
		if err != nil {
			return nil, fmt.Errorf("%s lump: record %d: %w", name, i/size, err)
		}
		out = append(out, v)
	}

	return out, nil
}

func (r record) u16(off int) uint16 { return binary.LittleEndian.Uint16(r[off:]) }
func (r record) i16(off int) int16  { return int16(r.u16(off)) }
func (r record) u32(off int) uint32 { return binary.LittleEndian.Uint32(r[off:]) }
func (r record) i32(off int) int32  { return int32(r.u32(off)) }
func (r record) f32(off int) float64 {
	return float64(math.Float32frombits(r.u32(off)))
}

// vec reads a Vector, rejecting NaN, infinities and absurd coordinates.
func (r record) vec(off int) (Vec3, error) {
	v := Vec3{r.f32(off), r.f32(off + 4), r.f32(off + 8)}
	if !v.Valid() {
		return Vec3{}, fmt.Errorf("invalid vector %v", v)
	}

	return v, nil
}
