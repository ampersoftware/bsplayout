package bsptest

import (
	"bytes"
	"encoding/binary"
)

func newEncoder() encoder {
	return encoder{}
}

// encoder writes little-endian structs.
type encoder struct{}

// pack writes values one after the other.
func (encoder) pack(values ...any) []byte {
	var buf bytes.Buffer
	for _, v := range values {
		if err := binary.Write(&buf, binary.LittleEndian, v); err != nil {
			panic(err)
		}
	}

	return buf.Bytes()
}
