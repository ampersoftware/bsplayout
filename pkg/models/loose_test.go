package models

import (
	stderrors "errors"
	"io/fs"
	"os"
	"testing"
)

func TestLoose_ReadsOnlyRegularFilesInsideTheRoot(t *testing.T) {
	f := newFixture(t)
	root, err := os.OpenRoot(f.game)
	if err != nil {
		t.Fatal(err)
	}
	l := newLoose(root)
	defer l.Close()
	if data, readErr := l.Read("models/stock/crate.phy"); readErr != nil || len(data) == 0 {
		t.Errorf("Read() = %d bytes, %v", len(data), readErr)
	}
	for _, name := range []string{"models", "../outside.mdl", "models/none.phy"} {
		if _, readErr := l.Read(name); !stderrors.Is(readErr, fs.ErrNotExist) {
			t.Errorf("Read(%q) = %v, want fs.ErrNotExist", name, readErr)
		}
	}
}
