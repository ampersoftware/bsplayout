package bsp

import (
	"math"
	"testing"
)

func TestVec3_ArithmeticFollowsTheComponents(t *testing.T) {
	a, b := Vec3{1, 2, 3}, Vec3{4, -5, 6}
	if a.Add(b) != (Vec3{5, -3, 9}) || a.Sub(b) != (Vec3{-3, 7, -3}) || a.Scale(2) != (Vec3{2, 4, 6}) {
		t.Error("Add, Sub or Scale is wrong")
	}
	if a.Dot(b) != 12 || a.Cross(b) != (Vec3{27, 6, -13}) || (Vec3{3, 4, 0}).Len() != 5 {
		t.Error("Dot, Cross or Len is wrong")
	}
	if a.Min(b) != (Vec3{1, -5, 3}) || a.Max(b) != (Vec3{4, 2, 6}) {
		t.Error("Min or Max is wrong")
	}
}

func TestVec3_ValidRejectsNaNInfinityAndFarPoints(t *testing.T) {
	for _, v := range []Vec3{{math.NaN(), 0, 0}, {0, math.Inf(1), 0}, {0, 0, maxCoord + 1}} {
		if v.Valid() {
			t.Errorf("%v is valid", v)
		}
	}
	if !(Vec3{maxCoord, -maxCoord, 0}).Valid() {
		t.Error("the limit itself is not valid")
	}
}

func TestVec3_RotateTurnsLikeTheEngine(t *testing.T) {
	for _, tc := range []struct{ angles, want Vec3 }{
		{Vec3{0, 90, 0}, Vec3{0, 1, 0}},   // yaw turns +X to +Y
		{Vec3{90, 0, 0}, Vec3{0, 0, -1}},  // pitch turns +X down
		{Vec3{0, 0, 0}, Vec3{1, 0, 0}},    // no turn
		{Vec3{0, 180, 0}, Vec3{-1, 0, 0}}, // half a turn
	} {
		if got := (Vec3{X: 1}).Rotate(tc.angles); got.Sub(tc.want).Len() > 1e-9 {
			t.Errorf("Rotate(%v) = %v, want %v", tc.angles, got, tc.want)
		}
	}
	if got := (Vec3{Y: 1}).Rotate(Vec3{0, 0, 90}); got.Sub(Vec3{Z: 1}).Len() > 1e-9 {
		t.Errorf("roll turns +Y to %v, want +Z", got)
	}
}
