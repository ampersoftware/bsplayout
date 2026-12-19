package bsp

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

const (
	// maxFileSize is the largest map Open reads.
	maxFileSize = 1 << 30
	// defaultDecompressedLimit caps the bytes all compressed lumps of a map
	// unpack to together.
	defaultDecompressedLimit = 512 << 20
)

// Open reads and parses a map from disk.
func Open(path string) (File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	if info.Size() > maxFileSize {
		return nil, fmt.Errorf("%s is larger than %d bytes", path, maxFileSize)
	}

	data := make([]byte, info.Size())
	if _, err = io.ReadFull(f, data); err != nil {
		return nil, err
	}

	return Parse(data)
}

// Parse reads a map from memory.
func Parse(data []byte) (File, error) {
	parsed, err := newParser(data, defaultDecompressedLimit).parse()
	if err != nil {
		return nil, err
	}

	return parsed, nil
}

// UnpackLZMA unpacks an LZMA stream whose properties and size are stored apart
// from it, as in zip files.
func UnpackLZMA(properties [5]byte, payload []byte, size uint32) ([]byte, error) {
	block := make([]byte, 0, valveLZMAHeaderSize+len(payload))
	block = append(block, "LZMA"...)
	block = binary.LittleEndian.AppendUint32(block, size)
	block = binary.LittleEndian.AppendUint32(block, uint32(len(payload)))
	block = append(block, properties[:]...)

	return newLZMADecoder(int64(size)).decompress(append(block, payload...))
}
