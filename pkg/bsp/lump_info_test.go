package bsp

import "testing"

func TestLumpInfo_CompressedWhenItHasAnUnpackedSize(t *testing.T) {
	if newLumpInfo(0, 10, 0, 0).Compressed() || !newLumpInfo(0, 10, 0, 20).Compressed() {
		t.Error("Compressed() is wrong")
	}
}
