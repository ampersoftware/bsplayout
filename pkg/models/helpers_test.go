package models

import (
	stderrors "errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestOpen_SearchesThePakBeforeTheGame(t *testing.T) {
	f := newFixture(t)
	l, err := Open(f.pak, f.game)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	for _, name := range []string{"models/custom/barrel.mdl", "models/stock/crate.mdl"} {
		if m, loadErr := l.Load(name); loadErr != nil || len(m.Hulls) != 1 {
			t.Errorf("Load(%q) = %+v, %v", name, m, loadErr)
		}
	}
}

func TestOpen_WorksWithoutPakOrGame(t *testing.T) {
	l, err := Open(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = l.Load("models/x.mdl"); !stderrors.Is(err, fs.ErrNotExist) {
		t.Errorf("Load() = %v, want fs.ErrNotExist", err)
	}
	if err = l.Close(); err != nil {
		t.Errorf("Close() = %v", err)
	}
}

func TestOpen_RejectsADamagedPakOrGame(t *testing.T) {
	if _, err := Open([]byte("not a zip"), ""); !stderrors.Is(err, ErrMalformed) {
		t.Errorf("Open(bad pak) = %v, want ErrMalformed", err)
	}
	if _, err := Open(nil, t.TempDir()); err == nil {
		t.Error("a directory without archives was opened as the game")
	}
	f := newFixture(t)
	if err := os.WriteFile(filepath.Join(f.game, "tf2_misc_dir.vpk"), []byte("junk junk junk"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(nil, f.game); !stderrors.Is(err, ErrMalformed) {
		t.Errorf("Open(damaged vpk) = %v, want ErrMalformed", err)
	}
}

func TestEmpty_HasNoModels(t *testing.T) {
	if _, err := Empty().Load("models/crate.mdl"); !stderrors.Is(err, fs.ErrNotExist) {
		t.Errorf("Load() = %v, want fs.ErrNotExist", err)
	}
}
