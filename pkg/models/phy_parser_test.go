package models

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestPHYParser_ReadsEveryPieceInGameUnits(t *testing.T) {
	box := func(x0, y0, z0, x1, y1, z1 float32) bsptest.Box {
		return bsptest.Box{Mins: bsptest.Vec{x0, y0, z0}, Maxs: bsptest.Vec{x1, y1, z1}}
	}
	hulls, err := newPHYParser(bsptest.PHY(box(-1, -2, -3, 4, 5, 6), box(10, 20, 30, 40, 50, 60), box(0, 0, 0, 1, 1, 1))).parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(hulls) != 3 {
		t.Fatalf("%d hulls", len(hulls))
	}
	found := false
	for _, h := range hulls {
		lo, hi := h.Bounds()
		if lo.Sub(bsp.Vec3{X: -1, Y: -2, Z: -3}).Len() < 1e-4 && hi.Sub(bsp.Vec3{X: 4, Y: 5, Z: 6}).Len() < 1e-4 {
			found = true
		}
		if len(h.Points) != 8 || len(h.Triangles) != 12 {
			t.Errorf("%d points, %d triangles", len(h.Points), len(h.Triangles))
		}
	}
	if !found {
		t.Errorf("the first box is missing from %v", hulls)
	}
}

func TestPHYParser_ReadsFilesWithoutTheVPHYTag(t *testing.T) {
	data := bsptest.PHY(bsptest.Box{Maxs: bsptest.Vec{8, 8, 8}})
	old := append(bytes.Clone(data[:20]), data[20+surfaceHeaderSize:]...)
	binary.LittleEndian.PutUint32(old[16:], uint32(len(old)-20))
	if hulls, err := newPHYParser(old).parse(); err != nil || len(hulls) != 1 {
		t.Errorf("%d hulls, %v", len(hulls), err)
	}
}

func TestPHYParser_RejectsCycles(t *testing.T) {
	data := bsptest.PHY(bsptest.Box{Maxs: bsptest.Vec{8, 8, 8}}, bsptest.Box{Maxs: bsptest.Vec{8, 8, 8}})
	// Point the right child of the second node at the root.
	root := 20 + surfaceHeaderSize + surfaceSize
	binary.LittleEndian.PutUint32(data[root+ledgeNodeSize:], uint32(0xffffffff-ledgeNodeSize+1))
	if _, err := newPHYParser(data).parse(); err == nil {
		t.Error("no error")
	}
}

func TestPHYParser_RejectsBrokenHeaders(t *testing.T) {
	good := bsptest.PHY(bsptest.Box{Maxs: bsptest.Vec{8, 8, 8}})
	damage := func(at int, value uint32) []byte {
		d := bytes.Clone(good)
		binary.LittleEndian.PutUint32(d[at:], value)
		return d
	}
	for name, data := range map[string][]byte{
		"short":           good[:10],
		"header size":     damage(0, 4),
		"solid size":      damage(16, 0x7fffffff),
		"collision type":  damage(20+4, 0x00010100),
		"truncated solid": good[:20+surfaceHeaderSize+10],
	} {
		if _, err := newPHYParser(data).parse(); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if hulls, err := newPHYParser(damage(8, 0)).parse(); err != nil || hulls != nil {
		t.Errorf("no solids: %v, %v", hulls, err)
	}
}

func FuzzPHYParser(f *testing.F) {
	f.Add(bsptest.PHY(bsptest.Box{Maxs: bsptest.Vec{8, 8, 8}}, bsptest.Box{Mins: bsptest.Vec{1, 2, 3}, Maxs: bsptest.Vec{4, 5, 6}}))
	f.Fuzz(func(t *testing.T, data []byte) {
		hulls, _ := newPHYParser(data).parse()
		for _, h := range hulls {
			for _, tri := range h.Triangles {
				if max(tri[0], tri[1], tri[2]) >= len(h.Points) {
					t.Fatal("index out of range")
				}
			}
		}
	})
}
