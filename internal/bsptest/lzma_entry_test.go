package bsptest

import (
	"bytes"
	"testing"
)

func TestLZMAEntry_WritesTheZipLZMAHeaderOnClose(t *testing.T) {
	var out bytes.Buffer
	e := newLZMAEntry(&out)
	e.WriteString("hello hello hello")
	if out.Len() != 0 {
		t.Error("the entry was written before Close")
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	// Version 9.20, then the 5 property bytes.
	if got := out.Bytes(); !bytes.Equal(got[:4], []byte{9, 20, 5, 0}) || len(got) < 9 {
		t.Errorf("entry = %v", got)
	}
}
