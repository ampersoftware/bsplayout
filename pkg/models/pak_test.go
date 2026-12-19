package models

import (
	"archive/zip"
	"bytes"
	stderrors "errors"
	"io/fs"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
)

func TestPak_ReadsLZMAAndStoredEntries(t *testing.T) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.CreateHeader(&zip.FileHeader{Name: "Models/Plain.MDL", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("plain")); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	stored, err := newPak(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if data, readErr := stored.Read("models/plain.mdl"); readErr != nil || string(data) != "plain" {
		t.Errorf("Read(stored) = %q, %v", data, readErr)
	}

	packed, err := newPak(bsptest.Zip(map[string][]byte{"models/a.phy": []byte("packed packed")}))
	if err != nil {
		t.Fatal(err)
	}
	if data, readErr := packed.Read("models/a.phy"); readErr != nil || string(data) != "packed packed" {
		t.Errorf("Read(lzma) = %q, %v", data, readErr)
	}
	if _, err = packed.Read("models/b.phy"); !stderrors.Is(err, fs.ErrNotExist) {
		t.Errorf("Read(missing) = %v", err)
	}
	if err = packed.Close(); err != nil {
		t.Errorf("Close() = %v", err)
	}
}
