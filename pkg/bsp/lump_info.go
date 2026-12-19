package bsp

func newLumpInfo(offset, length, version, uncompressedSize int) LumpInfo {
	return LumpInfo{Offset: offset, Length: length, Version: version, UncompressedSize: uncompressedSize}
}

// LumpInfo describes one entry of the lump directory, a lump_t.
type LumpInfo struct {
	Offset, Length int
	Version        int
	// UncompressedSize is the size of an LZMA compressed lump once unpacked,
	// and 0 for a lump stored as it is.
	UncompressedSize int
}

// Compressed reports whether the lump is stored with LZMA.
func (l LumpInfo) Compressed() bool { return l.UncompressedSize > 0 }
