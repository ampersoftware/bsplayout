package bsptest

import (
	"archive/zip"
	"bytes"
	"io"
	"slices"

	"github.com/ulikunitz/xz/lzma"
)

// boxFaces are the triangles of a box whose corner i is at the maximum of X, Y
// and Z for bits 0, 1 and 2.
var boxFaces = [12][3]uint16{
	{0, 2, 3}, {0, 3, 1}, {4, 5, 7}, {4, 7, 6}, {0, 1, 5}, {0, 5, 4},
	{2, 6, 7}, {2, 7, 3}, {0, 4, 6}, {0, 6, 2}, {1, 3, 7}, {1, 7, 5},
}

// Compress wraps data in Valve's LZMA header.
func Compress(data []byte) []byte {
	var buf bytes.Buffer
	w, err := lzma.WriterConfig{Size: int64(len(data)), DictCap: 1 << 16}.NewWriter(&buf)
	if err != nil {
		panic(err)
	}
	if _, err = w.Write(data); err != nil {
		panic(err)
	}
	if err = w.Close(); err != nil {
		panic(err)
	}
	std := buf.Bytes()

	return append(append([]byte("LZMA"), newEncoder().pack(uint32(len(data)), uint32(len(std)-13), [5]byte(std[:5]))...), std[13:]...)
}

// MDL returns the header of a solid model with the given bounds.
func MDL(mins, maxs Vec) []byte {
	return newEncoder().pack([4]byte{'I', 'D', 'S', 'T'}, int32(48), [96]byte{}, mins, maxs, [204]byte{}, int32(Solid), [72]byte{})
}

// PHY returns a physics mesh of boxes, given in game units. The tree that holds
// them is a chain: each inner node has a box on the left and the rest on the right.
func PHY(boxes ...Box) []byte {
	const surfaceSize, nodeSize, ledgeSize = 48, 28, 16 + 12*16 + 8*16
	e := newEncoder()
	nodes := 2*len(boxes) - 1
	ledges := surfaceSize + nodes*nodeSize

	body := e.pack([8]float32{}, int32(surfaceSize), [3]int32{})
	node := func(right, ledge int) { body = append(body, e.pack(int32(right), int32(ledge), [20]byte{})...) }
	for i := range boxes {
		if i != len(boxes)-1 {
			node(2*nodeSize, 0)
		}
		node(0, ledges+i*ledgeSize-len(body))
	}
	for _, b := range boxes {
		body = append(body, e.pack(int32(16+12*16), int32(0), uint32(0), int16(12), int16(0))...)
		for i, f := range boxFaces {
			body = append(body, e.pack(uint32(i), [2]uint16{f[0]}, [2]uint16{f[1]}, [2]uint16{f[2]})...)
		}
		for i := range 8 {
			p := b.Mins
			for axis := range 3 {
				if i>>axis&1 != 0 {
					p[axis] = b.Maxs[axis]
				}
			}
			const meters = 0.0254
			body = append(body, e.pack(p[0]*meters, -p[2]*meters, p[1]*meters, float32(0))...)
		}
	}
	solid := slices.Concat(e.pack([4]byte{'V', 'P', 'H', 'Y'}, int16(0x100), int16(0), int32(len(body)), Vec{}, int32(0)), body)

	return slices.Concat(e.pack(int32(16), int32(0), int32(1), int32(0)), e.pack(int32(len(solid))), solid)
}

// Zip packs files the way bspzip does for compressed maps: with LZMA. Files
// are written in name order, so the result does not depend on map order.
func Zip(files map[string][]byte) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	w.RegisterCompressor(14, func(out io.Writer) (io.WriteCloser, error) { return newLZMAEntry(out), nil })
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		f, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: 14})
		if err != nil {
			panic(err)
		}
		if _, err = f.Write(files[name]); err != nil {
			panic(err)
		}
	}
	if err := w.Close(); err != nil {
		panic(err)
	}

	return buf.Bytes()
}
