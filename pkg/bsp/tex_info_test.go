package bsp

import "testing"

func TestTexInfo_SkyCoversBothSkyFlags(t *testing.T) {
	if !newTexInfo(SurfSky, "").Sky() || !newTexInfo(SurfSky2D, "").Sky() || newTexInfo(0x1, "").Sky() {
		t.Error("Sky() is wrong")
	}
}
