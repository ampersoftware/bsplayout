package models

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
)

// fixture is a game directory with one model in its VPK archive, split between
// the tree and a numbered file, its mesh as a loose file, and a pak with three
// more models.
type fixture struct {
	root, game string
	pak        []byte
}

// newFixture writes the game directory of a fixture.
func newFixture(t *testing.T) fixture {
	t.Helper()
	box := bsptest.Box{Mins: bsptest.Vec{-8, -8, 0}, Maxs: bsptest.Vec{8, 8, 16}}
	mdl, phy := bsptest.MDL(box.Mins, box.Maxs), bsptest.PHY(box)
	f := fixture{root: t.TempDir()}
	f.game = filepath.Join(f.root, "tf")
	write := func(path string, data []byte) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	vpkFile := func(tree []byte) []byte {
		header := binary.LittleEndian.AppendUint32(nil, vpkSignature)
		header = binary.LittleEndian.AppendUint32(header, 2)
		header = binary.LittleEndian.AppendUint32(header, uint32(len(tree)))
		return append(append(header, make([]byte, 16)...), tree...)
	}
	write(filepath.Join(f.game, "tf2_misc_dir.vpk"), vpkFile(vpkTree("mdl", "models/stock", "crate", mdl[:10], uint32(len(mdl)-10))))
	write(filepath.Join(f.game, "tf2_misc_000.vpk"), append([]byte("skip"), mdl[10:]...))
	write(filepath.Join(f.root, "hl2", "hl2_misc_dir.vpk"), vpkFile([]byte{0}))
	write(filepath.Join(f.game, "models", "stock", "crate.phy"), phy)
	write(filepath.Join(f.root, "outside.mdl"), mdl)
	f.pak = bsptest.Zip(map[string][]byte{
		"models/Custom/Barrel.mdl": mdl, "models/custom/barrel.phy": phy,
		"models/custom/ghost.mdl": mdl,
		"models/custom/bad.mdl":   mdl, "models/custom/bad.phy": phy[:40],
		"materials/skip.vmt": []byte("x"),
	})

	return f
}

// vpkTree lists one file whose first bytes are in the tree itself, stored at
// offset 4 of archive 0.
func vpkTree(ext, dir, name string, preload []byte, length uint32) []byte {
	tree := []byte(ext + "\x00" + dir + "\x00" + name + "\x00")
	tree = append(tree, 0, 0, 0, 0)
	tree = binary.LittleEndian.AppendUint16(tree, uint16(len(preload)))
	tree = binary.LittleEndian.AppendUint16(tree, 0)
	tree = binary.LittleEndian.AppendUint32(tree, 4)
	tree = binary.LittleEndian.AppendUint32(tree, length)
	tree = append(tree, 0xff, 0xff)

	return append(append(tree, preload...), 0, 0, 0)
}
