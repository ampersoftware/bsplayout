package bsp

import "testing"

func TestDisplacement_TrianglesCoverTheSquareOnce(t *testing.T) {
	f, err := newParser(sample(false), defaultDecompressedLimit).parse()
	if err != nil {
		t.Fatal(err)
	}
	d := f.Displacements()[0]
	if d.Side() != 5 || len(d.Verts) != 25 || len(d.Triangles()) != 32 {
		t.Fatalf("side %d, %d vertices, %d triangles", d.Side(), len(d.Verts), len(d.Triangles()))
	}
	area := 0.0
	for _, tri := range d.Triangles() {
		a, b, c := d.Verts[tri[0]], d.Verts[tri[1]], d.Verts[tri[2]]
		cross := (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
		area += max(cross, -cross) / 2
	}
	if area != 128*128 {
		t.Errorf("triangles cover %g", area)
	}
}

func TestDisplacement_TrianglesAlternateTheirDiagonal(t *testing.T) {
	tris := newDisplacement(2, 0, 0).Triangles()
	if tris[0] != [3]int{0, 5, 6} || tris[2] != [3]int{1, 6, 2} {
		t.Errorf("first quads = %v, %v", tris[0:2], tris[2:4])
	}
}
