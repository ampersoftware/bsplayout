package models

import (
	stderrors "errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestVPK_ReadsTheTreeAndTheNumberedArchive(t *testing.T) {
	f := newFixture(t)
	v, err := newVPK(filepath.Join(f.game, "tf2_misc_dir.vpk"))
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	data, err := v.Read("models/stock/crate.mdl")
	if err != nil || string(data[:4]) != "IDST" {
		t.Errorf("Read() = %q, %v", data[:min(4, len(data))], err)
	}
	if _, err = v.Read("models/none.mdl"); !stderrors.Is(err, fs.ErrNotExist) {
		t.Errorf("Read(missing) = %v", err)
	}
}

func TestVPK_ReportsAMissingNumberedArchive(t *testing.T) {
	f := newFixture(t)
	if err := os.Remove(filepath.Join(f.game, "tf2_misc_000.vpk")); err != nil {
		t.Fatal(err)
	}
	v, err := newVPK(filepath.Join(f.game, "tf2_misc_dir.vpk"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = v.Read("models/stock/crate.mdl"); err == nil || stderrors.Is(err, fs.ErrNotExist) {
		t.Errorf("Read() = %v, want a damaged archive", err)
	}
}

func TestVPK_RejectsOtherFilesAndVersions(t *testing.T) {
	dir := t.TempDir()
	version := []byte{0x34, 0x12, 0xaa, 0x55, 3, 0, 0, 0, 0, 0, 0, 0}
	for name, data := range map[string][]byte{"junk": []byte("junk junk junk"), "version": version} {
		path := filepath.Join(dir, name+"_dir.vpk")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := newVPK(path); !stderrors.Is(err, ErrMalformed) {
			t.Errorf("%s: newVPK() = %v, want ErrMalformed", name, err)
		}
	}
	if _, err := newVPK(filepath.Join(dir, "missing_dir.vpk")); !stderrors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing: newVPK() = %v", err)
	}
}
