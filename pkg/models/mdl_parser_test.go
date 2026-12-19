package models

import (
	"math"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestMDLParser_ReadsTheBoundsAndContents(t *testing.T) {
	m, err := newMDLParser(bsptest.MDL(bsptest.Vec{-1, -2, -3}, bsptest.Vec{4, 5, 6})).parse()
	if err != nil || m.Contents != bsptest.Solid || m.Mins != (bsp.Vec3{X: -1, Y: -2, Z: -3}) || m.Maxs != (bsp.Vec3{X: 4, Y: 5, Z: 6}) {
		t.Errorf("parse() = %+v, %v", m, err)
	}
}

func TestMDLParser_RejectsNaNAndOtherFiles(t *testing.T) {
	nan := float32(math.NaN())
	for name, data := range map[string][]byte{
		"NaN":       bsptest.MDL(bsptest.Vec{nan, 0, 0}, bsptest.Vec{}),
		"short":     []byte("IDST"),
		"signature": append([]byte("XXXX"), make([]byte, mdlMinimumSize)...),
	} {
		if _, err := newMDLParser(data).parse(); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
