package bsp

import "testing"

func TestDispSource_DisplacementRaisesTheVerticesAlongTheirField(t *testing.T) {
	f, err := newParser(sample(false), defaultDecompressedLimit).parse()
	if err != nil {
		t.Fatal(err)
	}
	d := f.Displacements()[0]
	for i, want := range map[int]Vec3{0: {300, 100, 10}, 4: {428, 100, 10}, 12: {364, 164, 50}, 20: {300, 228, 10}, 24: {428, 228, 10}} {
		if d.Verts[i] != want {
			t.Errorf("vertex %d = %v, want %v", i, d.Verts[i], want)
		}
	}
	if d.Contents != ContentsSolid || d.Power != 2 {
		t.Errorf("contents %d, power %d", d.Contents, d.Power)
	}
}

func TestDispSource_DisplaceStartsAtTheCornerNearestTheStart(t *testing.T) {
	corners := [4]Vec3{{0, 0, 0}, {0, 10, 0}, {10, 10, 0}, {10, 0, 0}}
	field := make([]dispVert, 4)
	verts, err := newDispSource(nil, nil, nil, nil, nil).displace(corners, Vec3{10, 10, 0}, 2, field)
	if err != nil || verts[0] != (Vec3{10, 10, 0}) {
		t.Errorf("displace() = %v, %v, want to start at 10, 10", verts, err)
	}
}

func TestDispSource_DisplaceRejectsVerticesPushedOutOfTheWorld(t *testing.T) {
	field := []dispVert{newDispVert(Vec3{Z: 1}, maxCoord*2), {}, {}, {}}
	if _, err := newDispSource(nil, nil, nil, nil, nil).displace([4]Vec3{}, Vec3{}, 2, field); err == nil {
		t.Error("displace() accepted a vertex outside the world")
	}
}

func TestDispSource_QuadFollowsSurfedgesBackwards(t *testing.T) {
	s := newDispSource([]Vec3{{0, 0, 0}, {1, 0, 0}, {1, 1, 0}, {0, 1, 0}}, [][2]uint16{{0, 1}, {2, 1}, {2, 3}, {3, 0}}, []int32{0, -1, 2, 3}, nil, nil)
	corners, err := s.quad(newDispFace(0, 4))
	if err != nil || corners != [4]Vec3{{0, 0, 0}, {1, 0, 0}, {1, 1, 0}, {0, 1, 0}} {
		t.Errorf("quad() = %v, %v", corners, err)
	}
	if _, err = s.quad(newDispFace(0, 3)); err == nil {
		t.Error("a triangle was accepted as a quad")
	}
	if _, err = s.quad(newDispFace(2, 4)); err == nil {
		t.Error("surfedges past the end were accepted")
	}
}
