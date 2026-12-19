package models

func newVPKEntry(archive uint16, offset, length uint32) vpkEntry {
	return vpkEntry{archive: archive, offset: offset, length: length}
}

// vpkEntry says where the contents of one file of a VPK archive are.
type vpkEntry struct {
	archive        uint16
	offset, length uint32
	// preload holds the first bytes, which the tree itself stores.
	preload []byte
}
