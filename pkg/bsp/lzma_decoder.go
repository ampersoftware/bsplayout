package bsp

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/ulikunitz/xz/lzma"
)

const (
	// valveLZMAHeaderSize is sizeof(lzma_header_t) in public/tier1/lzmaDecoder.h:
	// "LZMA", uint32 actualSize, uint32 lzmaSize, 5 property bytes.
	valveLZMAHeaderSize = 17
	// standardLZMAHeaderSize is the classic .lzma header: 5 property bytes
	// followed by a uint64 uncompressed size.
	standardLZMAHeaderSize = 13
	// minDictSize is the smallest dictionary the LZMA format allows.
	minDictSize = 1 << 12
)

func newLZMADecoder(limit int64) *lzmaDecoder {
	return &lzmaDecoder{limit: limit}
}

// lzmaDecoder unpacks Valve LZMA blocks, refusing results above limit bytes.
type lzmaDecoder struct {
	limit int64
}

// isValve reports whether data starts with Valve's LZMA header.
func (d *lzmaDecoder) isValve(data []byte) bool {
	return len(data) >= valveLZMAHeaderSize && string(data[:4]) == "LZMA"
}

// convertHeader rewrites Valve's LZMA header into a standard one. It returns
// the standard header, the compressed payload and the uncompressed size.
//
// The dictionary size is clamped to the uncompressed size: a stream can never
// refer back further than it has written, and it stops a hostile header from
// making the decoder allocate gigabytes.
func (d *lzmaDecoder) convertHeader(data []byte) (header, payload []byte, size uint32, err error) {
	if !d.isValve(data) {
		return nil, nil, 0, fmt.Errorf("missing LZMA header")
	}

	size = binary.LittleEndian.Uint32(data[4:])
	packed := binary.LittleEndian.Uint32(data[8:])
	if uint64(packed) > uint64(len(data)-valveLZMAHeaderSize) {
		return nil, nil, 0, fmt.Errorf("LZMA payload of %d bytes exceeds the %d available", packed, len(data)-valveLZMAHeaderSize)
	}

	dict := min(binary.LittleEndian.Uint32(data[13:]), max(size, minDictSize))

	header = make([]byte, standardLZMAHeaderSize)
	header[0] = data[12]
	binary.LittleEndian.PutUint32(header[1:], dict)
	binary.LittleEndian.PutUint64(header[5:], uint64(size))

	return header, data[valveLZMAHeaderSize : valveLZMAHeaderSize+int(packed)], size, nil
}

// decompress unpacks one block.
func (d *lzmaDecoder) decompress(data []byte) ([]byte, error) {
	header, payload, size, err := d.convertHeader(data)
	if err != nil {
		return nil, err
	}
	if int64(size) > d.limit {
		return nil, fmt.Errorf("decompressed size %d exceeds the remaining limit of %d bytes", size, d.limit)
	}

	r, err := lzma.NewReader(io.MultiReader(bytes.NewReader(header), bytes.NewReader(payload)))
	if err != nil {
		return nil, fmt.Errorf("open LZMA stream: %w", err)
	}

	// Grow with the data instead of trusting the declared size up front.
	var out bytes.Buffer
	n, err := io.Copy(&out, io.LimitReader(r, int64(size)))
	if err != nil {
		return nil, fmt.Errorf("decode LZMA stream: %w", err)
	}
	if n != int64(size) {
		return nil, fmt.Errorf("LZMA stream produced %d bytes, expected %d", n, size)
	}

	return out.Bytes(), nil
}
