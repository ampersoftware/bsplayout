package bsptest

import (
	"bytes"
	"testing"
)

func TestEncoder_PackWritesLittleEndianInOrder(t *testing.T) {
	got := newEncoder().pack(uint16(0x0102), int32(-1), [2]uint8{7, 8})

	if !bytes.Equal(got, []byte{2, 1, 0xff, 0xff, 0xff, 0xff, 7, 8}) {
		t.Errorf("pack() = %v", got)
	}
}

func TestEncoder_PackPanicsOnValuesWithoutAFixedSize(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("pack() accepted a string")
		}
	}()
	newEncoder().pack("text")
}
