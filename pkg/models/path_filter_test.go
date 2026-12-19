package models

import "testing"

func TestPathFilter_NormalizesAndPicksModelFiles(t *testing.T) {
	p := newPathFilter()
	if got := p.normalize(`Models\Props//Crate.MDL`); got != "models/props/crate.mdl" {
		t.Errorf("normalize() = %q", got)
	}
	for name, want := range map[string]bool{"a.mdl": true, "a.phy": true, "a.vtx": false, "mdl": false} {
		if got := p.wanted(name); got != want {
			t.Errorf("wanted(%q) = %t", name, got)
		}
	}
}
