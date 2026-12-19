package bsptest

import (
	"encoding/binary"
	"slices"
	"strings"
)

// Map describes the file to write.
type Map struct {
	// Entities are lists of alternating keys and values.
	Entities [][]string
	Boxes    []Box
	Hills    []Hill
	Props    []Prop
	// Pak is the zip file with custom content, which is never compressed.
	Pak []byte
	// Compress packs the lumps the way bspzip -repack -compress does.
	Compress bool
}

// Bytes returns the file.
func (m Map) Bytes() []byte {
	var lumps [64][]byte
	var versions [64]uint32
	e := newEncoder()

	var text strings.Builder
	for _, entity := range m.Entities {
		text.WriteString("{\n")
		for i := 0; i+1 < len(entity); i += 2 {
			text.WriteString(`"` + entity[i] + `" "` + entity[i+1] + "\"\n")
		}
		text.WriteString("}\n")
	}
	lumps[lumpEntities] = append([]byte(text.String()), 0)

	lumps[lumpTexDataStringData] = []byte("DEV/FLOOR\x00tools/toolsskybox\x00")
	lumps[lumpTexDataStringTable] = e.pack(int32(0), int32(10))
	for i := range int32(2) {
		lumps[lumpTexData] = append(lumps[lumpTexData], e.pack([3]float32{}, i, [4]int32{})...)
		lumps[lumpTexInfo] = append(lumps[lumpTexInfo], e.pack([16]float32{}, i*surfSky, i)...)
	}

	m.writeBrushes(&lumps)
	versions[lumpLeafs] = 1
	m.writeHills(&lumps)
	lumps[lumpPakFile] = m.Pak

	// The header is filled in last, when the offsets are known.
	const headerSize = 1036
	out := make([]byte, headerSize)
	copy(out, "VBSP")
	binary.LittleEndian.PutUint32(out[4:], 20)
	binary.LittleEndian.PutUint32(out[headerSize-4:], 7)
	entry := func(i, offset, length int, uncompressed int) {
		copy(out[8+i*16:], e.pack(int32(offset), int32(length), versions[i], int32(uncompressed)))
	}
	for i, data := range lumps {
		if len(data) == 0 {
			continue
		}
		size := 0
		if m.Compress && i != lumpPakFile {
			size, data = len(data), Compress(data)
		}
		out = append(out, make([]byte, -len(out)&3)...)
		entry(i, len(out), len(data), size)
		out = append(out, data...)
	}

	if len(m.Props) > 0 {
		props, flags := m.props(), uint16(0)
		size := len(props)
		if m.Compress {
			props, flags = Compress(props), 1
		}
		start := len(out)
		const directory = 4 + 16
		out = append(out, e.pack(int32(1), uint32('s'<<24|'p'<<16|'r'<<8|'p'), flags, uint16(10), int32(start+directory), int32(size))...)
		out = append(out, props...)
		entry(lumpGameLump, start, len(out)-start, 0)
	}

	return out
}

// writeBrushes gives each model one leaf that holds all its brushes.
func (m Map) writeBrushes(lumps *[64][]byte) {
	e := newEncoder()
	models := 1
	for _, b := range m.Boxes {
		models = max(models, b.Model+1)
	}

	planes, sides, leafBrushes := 0, 0, 0
	for model := range models {
		first := leafBrushes
		mins, maxs := Vec{}, Vec{}
		for i, b := range m.Boxes {
			if b.Model != model {
				continue
			}
			contents, tex := b.Contents, int16(0)
			if contents == 0 {
				contents = Solid
			}
			if b.Sky {
				tex = 1
			}
			lumps[lumpBrushes] = append(lumps[lumpBrushes], e.pack(int32(sides), int32(6), contents)...)
			lumps[lumpLeafBrushes] = append(lumps[lumpLeafBrushes], e.pack(uint16(leafBrushes))...)
			leafBrushes++
			for axis := range 3 {
				for _, sign := range []float32{1, -1} {
					n, d := Vec{}, b.Maxs[axis]
					if n[axis] = sign; sign < 0 {
						d = -b.Mins[axis]
					}
					lumps[lumpPlanes] = append(lumps[lumpPlanes], e.pack(n, d, int32(axis))...)
					lumps[lumpBrushSides] = append(lumps[lumpBrushSides], e.pack(uint16(planes), tex, int16(-1), int16(0))...)
					planes++
					sides++
				}
				if i == 0 || b.Mins[axis] < mins[axis] {
					mins[axis] = b.Mins[axis]
				}
				maxs[axis] = max(maxs[axis], b.Maxs[axis])
			}
		}
		lumps[lumpLeafs] = append(lumps[lumpLeafs],
			e.pack(int32(1), [2]int16{}, [6]int16{}, [2]uint16{}, uint16(first), uint16(leafBrushes-first), [2]int16{})...)
		lumps[lumpModels] = append(lumps[lumpModels], e.pack(mins, maxs, Vec{}, int32(-model-1), [2]int32{})...)
	}
}

// writeHills adds a power 2 displacement for every hill.
func (m Map) writeHills(lumps *[64][]byte) {
	const side = 5
	e := newEncoder()
	for i, h := range m.Hills {
		corners := [4]Vec{{h.X, h.Y, h.Z}, {h.X, h.Y + h.Size, h.Z}, {h.X + h.Size, h.Y + h.Size, h.Z}, {h.X + h.Size, h.Y, h.Z}}
		for c := range 4 {
			lumps[lumpVertexes] = append(lumps[lumpVertexes], e.pack(corners[c])...)
			lumps[lumpEdges] = append(lumps[lumpEdges], e.pack(uint16(i*4+c), uint16(i*4+(c+1)%4))...)
			lumps[lumpSurfEdges] = append(lumps[lumpSurfEdges], e.pack(int32(i*4+c))...)
		}
		lumps[lumpFaces] = append(lumps[lumpFaces], e.pack(int32(0), int32(i*4), int16(4), [46]byte{})...)
		lumps[lumpDispInfo] = append(lumps[lumpDispInfo],
			e.pack(corners[0], int32(i*side*side), int32(0), int32(2), int32(0), float32(0), int32(Solid), uint16(i), [138]byte{})...)
		for v := range side * side {
			dist := float32(0)
			if v == side*side/2 {
				dist = h.Height
			}
			lumps[lumpDispVerts] = append(lumps[lumpDispVerts], e.pack(Vec{0, 0, 1}, dist, float32(0))...)
		}
	}
}

// props returns a version 10 static prop lump, whose records have 72 bytes.
func (m Map) props() []byte {
	e := newEncoder()
	var names []string
	for _, p := range m.Props {
		if !slices.Contains(names, p.model()) {
			names = append(names, p.model())
		}
	}
	out := e.pack(int32(len(names)))
	for _, name := range names {
		field := [128]byte{}
		copy(field[:], name)
		out = append(out, field[:]...)
	}
	out = append(out, e.pack(int32(1), uint16(0), int32(len(m.Props)))...)
	for _, p := range m.Props {
		model := uint16(slices.Index(names, p.model()))
		out = append(out, e.pack(p.Origin, p.Angles, model, uint16(0), uint16(1), p.solid(), uint8(0), [40]byte{})...)
	}

	return out
}
