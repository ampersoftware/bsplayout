package surface

import "testing"

func TestBuild_SamplesTheReachedFloors(t *testing.T) {
	scene, grid := flooded(t, vec{}, room...)
	m, err := Build(scene, grid, Options{Unit: 8})
	if err != nil {
		t.Fatal(err)
	}
	if l := at(m, 0, 0); len(l) != 1 || l[0].Edges != [4]Edge{} {
		t.Errorf("levels in the middle = %+v", l)
	}
}

func TestBuild_ReturnsNoMapOnError(t *testing.T) {
	scene, grid := flooded(t, vec{}, room...)
	if m, err := Build(scene, grid, Options{Unit: 1e-3}); m != nil || err == nil {
		t.Errorf("Build() = %v, %v", m, err)
	}
}
