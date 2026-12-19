package models

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// vpkEntrySize is sizeof(VPKDirectoryEntry) from public/vpklib/packedstore.h.
const vpkEntrySize = 18

func newVPKTreeParser(tree []byte) *vpkTreeParser {
	return &vpkTreeParser{tree: tree, filter: newPathFilter()}
}

// vpkTreeParser reads the file list of a VPK archive: extensions, which hold
// directories, which hold names. An empty string ends each of these levels.
type vpkTreeParser struct {
	tree   []byte
	filter pathFilter
}

// parse returns the model files of the list by name.
func (p *vpkTreeParser) parse() (map[string]vpkEntry, error) {
	files := map[string]vpkEntry{}
	for {
		ext, ok := p.text()
		if !ok {
			return nil, p.truncated()
		}
		if ext == "" {
			return files, nil
		}
		for {
			dir, dirOK := p.text()
			if !dirOK {
				return nil, p.truncated()
			}
			if dir == "" {
				break
			}
			for {
				name, nameOK := p.text()
				if !nameOK {
					return nil, p.truncated()
				}
				if name == "" {
					break
				}
				if len(p.tree) < vpkEntrySize {
					return nil, p.truncated()
				}
				preload := int(binary.LittleEndian.Uint16(p.tree[4:]))
				e := newVPKEntry(binary.LittleEndian.Uint16(p.tree[6:]), binary.LittleEndian.Uint32(p.tree[8:]), binary.LittleEndian.Uint32(p.tree[12:]))
				if p.tree = p.tree[vpkEntrySize:]; len(p.tree) < preload {
					return nil, p.truncated()
				}
				e.preload, p.tree = p.tree[:preload], p.tree[preload:]
				if full := p.filter.normalize(dir + "/" + name + "." + ext); p.filter.wanted(full) {
					files[full] = e
				}
			}
		}
	}
}

// text reads one zero-terminated string.
func (p *vpkTreeParser) text() (string, bool) {
	s, rest, ok := bytes.Cut(p.tree, []byte{0})
	p.tree = rest

	return string(s), ok
}

// truncated is the error of a list that ends too early.
func (p *vpkTreeParser) truncated() error {
	return fmt.Errorf("%w: the file list is truncated", ErrMalformed)
}
