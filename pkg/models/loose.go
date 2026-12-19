package models

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

var _ Source = (*loose)(nil)

func newLoose(root *os.Root) *loose {
	return &loose{root: root}
}

// loose is a directory of unpacked files.
type loose struct {
	root *os.Root
}

func (l *loose) Read(name string) ([]byte, error) {
	// A map may name any path, and the root refuses those that leave it.
	if !filepath.IsLocal(name) {
		return nil, fs.ErrNotExist
	}
	f, err := l.root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fs.ErrNotExist
	}
	if info.Size() > maxFileSize {
		return nil, ErrTooLarge
	}

	return io.ReadAll(io.LimitReader(f, maxFileSize))
}

func (l *loose) Close() error { return l.root.Close() }
