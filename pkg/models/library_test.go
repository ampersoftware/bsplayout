package models

import (
	stderrors "errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestLibrary_LoadsModelsByAnySpellingOfTheirPath(t *testing.T) {
	f := newFixture(t)
	l, err := Open(f.pak, f.game)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	for name, hulls := range map[string]int{
		`models\custom\BARREL.mdl`: 1, "models/custom/ghost.mdl": 0, "models/stock/crate.mdl": 1, "models/./stock/crate.mdl": 1,
	} {
		m, loadErr := l.Load(name)
		if loadErr != nil {
			t.Errorf("%s: %v", name, loadErr)
			continue
		}
		if len(m.Hulls) != hulls || m.Contents != bsptest.Solid || m.Maxs != (bsp.Vec3{X: 8, Y: 8, Z: 16}) {
			t.Errorf("%s: %+v", name, m)
		}
	}
}

func TestLibrary_DoesNotLeaveTheGameDirectory(t *testing.T) {
	f := newFixture(t)
	l, err := Open(f.pak, f.game)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	for _, name := range []string{"models/none.mdl", "../outside.mdl", filepath.Join(f.root, "outside.mdl"), ""} {
		if _, loadErr := l.Load(name); !stderrors.Is(loadErr, fs.ErrNotExist) {
			t.Errorf("%q: error = %v", name, loadErr)
		}
	}
}

func TestLibrary_ReportsADamagedMeshAndRemembersIt(t *testing.T) {
	f := newFixture(t)
	l, err := Open(f.pak, "")
	if err != nil {
		t.Fatal(err)
	}
	_, first := l.Load("models/custom/bad.mdl")
	_, second := l.Load("models/custom/bad.mdl")
	if !stderrors.Is(first, ErrMalformed) || !strings.Contains(first.Error(), "bad.phy") || first != second {
		t.Errorf("Load() = %v, then %v", first, second)
	}
}

func TestLibrary_CapsTheTotalSize(t *testing.T) {
	f := newFixture(t)
	p, err := newPak(f.pak)
	if err != nil {
		t.Fatal(err)
	}
	l := newLibrary([]Source{p})
	l.budget = 10
	if _, err = l.Load("models/custom/barrel.mdl"); !stderrors.Is(err, ErrTooLarge) {
		t.Errorf("Load() = %v, want ErrTooLarge", err)
	}
}

func TestLibrary_RejectsAFileThatIsNotAModel(t *testing.T) {
	p, err := newPak(bsptest.Zip(map[string][]byte{"models/x.mdl": []byte("nope")}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = newLibrary([]Source{p}).Load("models/x.mdl"); !stderrors.Is(err, ErrMalformed) {
		t.Errorf("Load() = %v, want ErrMalformed", err)
	}
}
