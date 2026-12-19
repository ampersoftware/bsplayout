package models

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestModel_SolidFollowsThePlayerSolidMask(t *testing.T) {
	for contents, want := range map[int32]bool{bsp.ContentsSolid: true, bsp.ContentsMonster: true, bsp.ContentsWater: false, 0: false} {
		if got := newModel(contents, bsp.Vec3{}, bsp.Vec3{}).Solid(); got != want {
			t.Errorf("Solid() with contents %#x = %t, want %t", contents, got, want)
		}
	}
}
