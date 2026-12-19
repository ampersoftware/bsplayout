package models

import (
	stderrors "errors"
	"testing"
)

func TestVPKTreeParser_KeepsOnlyModelFiles(t *testing.T) {
	tree := vpkTree("mdl", "Models/Stock", "Crate", []byte("ab"), 3)
	files, err := newVPKTreeParser(tree).parse()
	if err != nil {
		t.Fatal(err)
	}
	e, ok := files["models/stock/crate.mdl"]
	if len(files) != 1 || !ok || string(e.preload) != "ab" || e.length != 3 || e.offset != 4 {
		t.Errorf("parse() = %+v", files)
	}
	other, err := newVPKTreeParser(vpkTree("vmt", "materials", "x", nil, 1)).parse()
	if err != nil || len(other) != 0 {
		t.Errorf("parse(materials) = %+v, %v", other, err)
	}
}

func TestVPKTreeParser_RejectsATruncatedList(t *testing.T) {
	tree := vpkTree("mdl", "models", "crate", []byte("ab"), 3)
	for _, n := range []int{0, 3, 10, 20, len(tree) - 6} {
		if _, err := newVPKTreeParser(tree[:n]).parse(); !stderrors.Is(err, ErrMalformed) {
			t.Errorf("cut to %d: parse() = %v, want ErrMalformed", n, err)
		}
	}
}

func FuzzVPKTreeParser(f *testing.F) {
	f.Add(vpkTree("mdl", "models", "crate", []byte("ab"), 3))
	f.Fuzz(func(t *testing.T, data []byte) { _, _ = newVPKTreeParser(data).parse() })
}
