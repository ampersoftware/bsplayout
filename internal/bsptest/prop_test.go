package bsptest

import "testing"

func TestProp_DefaultsToASolidCrate(t *testing.T) {
	if p := (Prop{}); p.model() != DefaultPropModel || p.solid() != SolidVPhysics {
		t.Errorf("defaults = %q, %d", p.model(), p.solid())
	}
	if p := (Prop{Model: "m", Solid: SolidBBox}); p.model() != "m" || p.solid() != SolidBBox {
		t.Errorf("set = %q, %d", p.model(), p.solid())
	}
	if p := (Prop{Solid: SolidBBox, NotSolid: true}); p.solid() != SolidNone {
		t.Errorf("NotSolid = %d", p.solid())
	}
}
