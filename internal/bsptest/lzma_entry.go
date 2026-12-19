package bsptest

import (
	"bytes"
	"io"
	"slices"
)

func newLZMAEntry(out io.Writer) *lzmaEntry {
	return &lzmaEntry{out: out}
}

// lzmaEntry compresses one zip entry the way bspzip does.
type lzmaEntry struct {
	bytes.Buffer
	out io.Writer
}

func (e *lzmaEntry) Close() error {
	// Valve's header has the properties at 12 and the stream at 17.
	packed := Compress(e.Bytes())
	_, err := e.out.Write(slices.Concat([]byte{9, 20, 5, 0}, packed[12:]))

	return err
}
