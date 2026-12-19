package models

import (
	"encoding/binary"
	stderrors "errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// VPK constants from public/vpklib/packedstore.h.
const (
	vpkSignature = 0x55aa1234
	// vpkInDirectory marks files stored behind the tree of the _dir file.
	vpkInDirectory = 0x7fff
	// maxVPKTree caps the size of the file list.
	maxVPKTree = 256 << 20
)

var _ Source = (*vpk)(nil)

func newVPK(path string) (*vpk, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	header := make([]byte, 12)
	if _, err = io.ReadFull(f, header); err != nil || binary.LittleEndian.Uint32(header) != vpkSignature {
		return nil, fmt.Errorf("%w: %s is not a VPK file", ErrMalformed, path)
	}
	size := int64(len(header))
	switch version := binary.LittleEndian.Uint32(header[4:]); version {
	case 1:
	case 2:
		size += 16
	default:
		return nil, fmt.Errorf("%w: %s: unsupported VPK version %d", ErrMalformed, path, version)
	}
	treeSize := int64(binary.LittleEndian.Uint32(header[8:]))
	if treeSize > maxVPKTree {
		return nil, fmt.Errorf("%w: %s: the file list has %d bytes", ErrTooLarge, path, treeSize)
	}
	tree, err := io.ReadAll(io.NewSectionReader(f, size, treeSize))
	if err != nil {
		return nil, err
	}

	v := &vpk{prefix: strings.TrimSuffix(path, "dir.vpk"), data: size + treeSize, open: map[uint16]*os.File{}}
	if v.files, err = newVPKTreeParser(tree).parse(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return v, nil
}

// vpk is one of the game's archives: a _dir file with the list of files, and
// numbered files with their contents.
type vpk struct {
	prefix string
	// data is where the contents in the _dir file start.
	data  int64
	files map[string]vpkEntry
	open  map[uint16]*os.File
}

func (v *vpk) Read(name string) ([]byte, error) {
	e, ok := v.files[name]
	if !ok {
		return nil, fs.ErrNotExist
	}
	if e.length > maxFileSize {
		return nil, ErrTooLarge
	}

	offset := int64(e.offset)
	path := fmt.Sprintf("%s%03d.vpk", v.prefix, e.archive)
	if e.archive == vpkInDirectory {
		offset += v.data
		path = v.prefix + "dir.vpk"
	}
	f := v.open[e.archive]
	if f == nil {
		var err error
		if f, err = os.Open(path); err != nil {
			// Not fs.ErrNotExist: the list says that the file is there.
			return nil, fmt.Errorf("incomplete archive: %v", err)
		}
		v.open[e.archive] = f
	}
	out := make([]byte, len(e.preload)+int(e.length))
	copy(out, e.preload)
	if _, err := io.ReadFull(io.NewSectionReader(f, offset, int64(e.length)), out[len(e.preload):]); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return out, nil
}

func (v *vpk) Close() error {
	var errs []error
	for _, f := range v.open {
		errs = append(errs, f.Close())
	}

	return stderrors.Join(errs...)
}
