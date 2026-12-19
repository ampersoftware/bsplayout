package models

import (
	"archive/zip"
	"bytes"
	stderrors "errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// zipLZMA is the compression method of bspzip, which archive/zip lacks.
const zipLZMA = 14

var _ Source = pak(nil)

func newPak(data []byte) (pak, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("%w: pak lump: %w", ErrMalformed, err)
	}

	filter := newPathFilter()
	p := pak{}
	for _, f := range r.File {
		if name := filter.normalize(f.Name); filter.wanted(name) {
			p[name] = f
		}
	}

	return p, nil
}

// pak is the zip file in a map's pak lump.
type pak map[string]*zip.File

func (p pak) Read(name string) ([]byte, error) {
	f := p[name]
	if f == nil {
		return nil, fs.ErrNotExist
	}
	if f.UncompressedSize64 > maxFileSize || f.CompressedSize64 > maxFileSize {
		return nil, ErrTooLarge
	}

	if f.Method != zipLZMA {
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer r.Close()

		return io.ReadAll(io.LimitReader(r, maxFileSize))
	}

	r, err := f.OpenRaw()
	if err != nil {
		return nil, err
	}
	packed, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	// The stream follows a version, the size of the properties and the
	// properties themselves.
	const header = 4 + 5
	if len(packed) < header || packed[2] != 5 || packed[3] != 0 {
		return nil, stderrors.New("invalid LZMA header")
	}

	return bsp.UnpackLZMA([5]byte(packed[4:header]), packed[header:], uint32(f.UncompressedSize64))
}

func (pak) Close() error { return nil }
