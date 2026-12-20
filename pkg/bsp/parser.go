package bsp

import (
	"bytes"
	"encoding/binary"
	stderrors "errors"
	"fmt"
	"strings"
)

const (
	// supportedVersion is the BSP version of Team Fortress 2 maps.
	supportedVersion = 20
	// headerSize is sizeof(dheader_t) in public/bspfile.h.
	headerSize = 8 + LumpCount*16 + 4
	// goldSrcVersion is BSPVERSION from common/bspfile.h of the Half-Life SDK.
	// The file starts with it instead of a signature.
	goldSrcVersion = 30
	// goldSrcLumpCount is HEADER_LUMPS from common/bspfile.h. The lumps read
	// here have the same indexes as in Source: entities, planes, nodes, leafs
	// and models.
	goldSrcLumpCount = 15
	// goldSrcHeaderSize is sizeof(dheader_t) in common/bspfile.h.
	goldSrcHeaderSize = 4 + goldSrcLumpCount*8
	// textureNameLength is TEXTURE_NAME_LENGTH from public/bspfile.h.
	textureNameLength = 128
)

// Record sizes of GoldSrc maps: dnode_t, dleaf_t and dmodel_t from
// common/bspfile.h of the Half-Life SDK.
const (
	goldSrcNodeSize  = 24
	goldSrcLeafSize  = 28
	goldSrcModelSize = 64
)

// Game lump constants from public/gamebspfile.h.
const (
	gameLumpFlagCompressed = 1
	gameLumpStaticProps    = 's'<<24 | 'p'<<16 | 'r'<<8 | 'p'
	staticPropNameLength   = 128
	staticPropSolidOffset  = 30
	staticPropMinSize      = 56 // sizeof(StaticPropLumpV4_t)
)

func newParser(data []byte, budget int64) *parser {
	return &parser{data: data, file: newFile(), budget: budget}
}

// parser holds the raw file and what is left of the decompression allowance.
type parser struct {
	data   []byte
	file   *file
	budget int64
}

// parse reads the whole file. Errors other than those of the header are
// ErrMalformed.
func (p *parser) parse() (*file, error) {
	if err := p.readHeader(); err != nil {
		return nil, p.wrap(err)
	}
	steps := []func() error{
		p.readEntities, p.readPlanes, p.readNodes, p.readLeafs, p.readLeafBrushes,
		p.readBrushes, p.readTexInfo, p.readModels, p.readDisplacements,
	}
	if p.file.engine == GoldSrc {
		// Leaves come before nodes so that the children can be checked.
		steps = []func() error{p.readEntities, p.readPlanes, p.readGoldSrcLeafs, p.readGoldSrcNodes, p.readGoldSrcModels}
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return nil, p.wrap(err)
		}
	}
	if p.file.engine == GoldSrc {
		return p.file, nil
	}
	p.file.staticPropErr = p.readStaticProps()
	p.file.pak, p.file.pakErr = p.lump(LumpPakFile)

	return p.file, nil
}

// wrap makes an error that none of the sentinels describe ErrMalformed.
func (p *parser) wrap(err error) error {
	if !stderrors.Is(err, ErrNotBSP) && !stderrors.Is(err, ErrUnsupported) && !stderrors.Is(err, ErrMalformed) {
		return fmt.Errorf("%w: %w", ErrMalformed, err)
	}

	return err
}

func (p *parser) readHeader() error {
	if len(p.data) >= goldSrcHeaderSize && binary.LittleEndian.Uint32(p.data) == goldSrcVersion {
		return p.readGoldSrcHeader()
	}
	if len(p.data) < headerSize {
		return fmt.Errorf("%w: only %d bytes", ErrNotBSP, len(p.data))
	}
	if string(p.data[:4]) != "VBSP" {
		return fmt.Errorf("%w: neither a VBSP signature nor GoldSrc version %d", ErrNotBSP, goldSrcVersion)
	}

	p.file.version = int(int32(binary.LittleEndian.Uint32(p.data[4:])))
	if p.file.version != supportedVersion {
		return fmt.Errorf("%w: BSP version %d, only version %d (Team Fortress 2) and GoldSrc version %d are supported",
			ErrUnsupported, p.file.version, supportedVersion, goldSrcVersion)
	}

	for i := range p.file.lumps {
		e := record(p.data[8+i*16 : 8+i*16+16])
		offset, length := int64(e.i32(0)), int64(e.i32(4))
		if offset < 0 || length < 0 || (length > 0 && offset+length > int64(len(p.data))) {
			return fmt.Errorf("lump %d: range %d+%d is outside the %d byte file", i, offset, length, len(p.data))
		}
		p.file.lumps[i] = newLumpInfo(int(offset), int(length), int(e.i32(8)), int(e.u32(12)))
	}
	p.file.revision = int(int32(binary.LittleEndian.Uint32(p.data[headerSize-4:])))

	return nil
}

// readGoldSrcHeader reads the directory of a GoldSrc map, whose entries have
// no version and are never compressed.
func (p *parser) readGoldSrcHeader() error {
	p.file.engine, p.file.version = GoldSrc, goldSrcVersion
	for i := range goldSrcLumpCount {
		e := record(p.data[4+i*8 : 4+i*8+8])
		offset, length := int64(e.i32(0)), int64(e.i32(4))
		if offset < 0 || length < 0 || (length > 0 && offset+length > int64(len(p.data))) {
			return fmt.Errorf("lump %d: range %d+%d is outside the %d byte file", i, offset, length, len(p.data))
		}
		p.file.lumps[i] = newLumpInfo(int(offset), int(length), 0, 0)
	}

	return nil
}

// lump returns the contents of a lump, decompressed when needed.
func (p *parser) lump(index int) ([]byte, error) {
	info := p.file.lumps[index]
	if info.Length == 0 {
		return nil, nil
	}

	raw := p.data[info.Offset : info.Offset+info.Length]
	if !info.Compressed() {
		return raw, nil
	}

	out, err := p.decompress(raw)
	if err != nil {
		return nil, fmt.Errorf("lump %d: %w", index, err)
	}
	if len(out) != info.UncompressedSize {
		return nil, fmt.Errorf("lump %d: decompressed to %d bytes, directory says %d", index, len(out), info.UncompressedSize)
	}

	return out, nil
}

// decompress unpacks an LZMA block and charges it to the budget.
func (p *parser) decompress(raw []byte) ([]byte, error) {
	out, err := newLZMADecoder(p.budget).decompress(raw)
	if err != nil {
		return nil, err
	}
	p.budget -= int64(len(out))

	return out, nil
}

func (p *parser) readEntities() error {
	data, err := p.lump(LumpEntities)
	if err != nil {
		return err
	}
	p.file.entities, err = newEntityParser(data).parse()
	if err == nil && len(p.file.entities) == 0 {
		err = stderrors.New("entity lump is empty")
	}

	return err
}

func (p *parser) readPlanes() error {
	data, err := p.lump(LumpPlanes)
	if err != nil {
		return err
	}
	p.file.planes, err = records(data, "plane", 20, func(r record) (Plane, error) {
		n, vecErr := r.vec(0)
		if vecErr != nil {
			return Plane{}, vecErr
		}
		if l := n.Len(); l < 0.9 || l > 1.1 {
			return Plane{}, fmt.Errorf("normal has length %g", l)
		}
		// A unit normal can put the plane of a valid point up to sqrt(3) out.
		d := r.f32(12)
		if !(Vec3{X: d / 2}).Valid() {
			return Plane{}, fmt.Errorf("invalid distance %g", d)
		}

		return newPlane(n, d), nil
	})

	return err
}

func (p *parser) readNodes() error {
	data, err := p.lump(LumpNodes)
	if err != nil {
		return err
	}
	p.file.nodes, err = records(data, "node", 32, func(r record) (Node, error) {
		return newNode(r.i32(0), r.i32(4), r.i32(8)), nil
	})

	return err
}

func (p *parser) readLeafs() error {
	data, err := p.lump(LumpLeafs)
	if err != nil {
		return err
	}

	// Version 0 leaves embed a 24 byte CompressedLightCube, which version 1
	// moved to its own lump.
	size := 32
	switch v := p.file.lumps[LumpLeafs].Version; v {
	case 0:
		size = 56
	case 1:
	default:
		return fmt.Errorf("%w: leaf lump version %d", ErrUnsupported, v)
	}
	p.file.leafs, err = records(data, "leaf", size, func(r record) (Leaf, error) {
		return newLeaf(r.i32(0), r.u16(24), r.u16(26)), nil
	})

	return err
}

func (p *parser) readLeafBrushes() error {
	data, err := p.lump(LumpLeafBrushes)
	if err != nil {
		return err
	}
	p.file.leafBrushes, err = records(data, "leafbrush", 2, func(r record) (uint16, error) { return r.u16(0), nil })

	return err
}

func (p *parser) readBrushes() error {
	data, err := p.lump(LumpBrushSides)
	if err != nil {
		return err
	}
	p.file.brushSides, err = records(data, "brushside", 8, func(r record) (BrushSide, error) {
		s := newBrushSide(r.u16(0), r.i16(2), r[6] != 0)
		if int(s.Plane) >= len(p.file.planes) {
			return s, fmt.Errorf("plane %d is out of range", s.Plane)
		}

		return s, nil
	})
	if err != nil {
		return err
	}

	if data, err = p.lump(LumpBrushes); err != nil {
		return err
	}
	p.file.brushes, err = records(data, "brush", 12, func(r record) (Brush, error) {
		b := newBrush(r.i32(0), r.i32(4), r.i32(8))
		if !newIndexRange(b.FirstSide, b.NumSides).within(len(p.file.brushSides)) {
			return b, fmt.Errorf("sides %d+%d are out of range", b.FirstSide, b.NumSides)
		}

		return b, nil
	})

	return err
}

// readTexInfo resolves texinfo -> texdata -> string table -> string data.
func (p *parser) readTexInfo() error {
	strData, err := p.lump(LumpTexDataStringData)
	if err != nil {
		return err
	}
	data, err := p.lump(LumpTexDataStringTable)
	if err != nil {
		return err
	}
	names, err := records(data, "texture name table", 4, func(r record) (string, error) {
		off := r.i32(0)
		if off < 0 || int(off) >= len(strData) {
			return "", fmt.Errorf("offset %d is out of range", off)
		}
		// Cutting at the longest name bounds the work when many entries point
		// into one unterminated blob.
		name, _, _ := bytes.Cut(strData[off:min(int(off)+textureNameLength, len(strData))], []byte{0})

		return strings.ToLower(string(name)), nil
	})
	if err != nil {
		return err
	}

	if data, err = p.lump(LumpTexData); err != nil {
		return err
	}
	texData, err := records(data, "texdata", 32, func(r record) (string, error) {
		i := r.i32(12)
		if i < 0 || int(i) >= len(names) {
			return "", fmt.Errorf("name %d is out of range", i)
		}

		return names[i], nil
	})
	if err != nil {
		return err
	}

	if data, err = p.lump(LumpTexInfo); err != nil {
		return err
	}
	p.file.texInfos, err = records(data, "texinfo", 72, func(r record) (TexInfo, error) {
		i := r.i32(68)
		if i < 0 {
			return newTexInfo(r.i32(64), ""), nil
		}
		if int(i) >= len(texData) {
			return TexInfo{}, fmt.Errorf("texdata %d is out of range", i)
		}

		return newTexInfo(r.i32(64), texData[i]), nil
	})

	return err
}

func (p *parser) readModels() error {
	data, err := p.lump(LumpModels)
	if err != nil {
		return err
	}
	p.file.models, err = records(data, "model", 48, func(r record) (Model, error) {
		mins, vecErr := r.vec(0)
		if vecErr != nil {
			return Model{}, vecErr
		}
		maxs, vecErr := r.vec(12)

		return newModel(mins, maxs, r.i32(36)), vecErr
	})
	if err == nil && len(p.file.models) == 0 {
		err = stderrors.New("model lump is empty")
	}

	return err
}

// readGoldSrcLeafs reads leaves, which keep only their contents.
func (p *parser) readGoldSrcLeafs() error {
	data, err := p.lump(LumpLeafs)
	if err != nil {
		return err
	}
	p.file.leafs, err = records(data, "leaf", goldSrcLeafSize, func(r record) (Leaf, error) {
		return newLeaf(r.i32(0), 0, 0), nil
	})
	if err == nil && len(p.file.leafs) == 0 {
		err = stderrors.New("leaf lump is empty")
	}

	return err
}

// readGoldSrcNodes reads nodes, whose children are 16 bit, and checks every
// index they hold, so that the trees can be walked without further checks.
func (p *parser) readGoldSrcNodes() error {
	data, err := p.lump(LumpNodes)
	if err != nil {
		return err
	}
	count := len(data) / goldSrcNodeSize
	p.file.nodes, err = records(data, "node", goldSrcNodeSize, func(r record) (Node, error) {
		n := newNode(r.i32(0), int32(r.i16(4)), int32(r.i16(6)))
		if n.Plane < 0 || int(n.Plane) >= len(p.file.planes) {
			return n, fmt.Errorf("plane %d is out of range", n.Plane)
		}
		for _, child := range n.Children {
			if childErr := p.checkChild(child, count); childErr != nil {
				return n, childErr
			}
		}

		return n, nil
	})

	return err
}

// checkChild checks a node index, or a leaf index stored as -(leaf+1).
func (p *parser) checkChild(child int32, nodes int) error {
	if child >= 0 && int(child) >= nodes {
		return fmt.Errorf("node %d is out of range", child)
	}
	if leaf := -(int64(child) + 1); child < 0 && leaf >= int64(len(p.file.leafs)) {
		return fmt.Errorf("leaf %d is out of range", leaf)
	}

	return nil
}

// readGoldSrcModels reads the models with the head node of their point hull,
// hull 0. The other hulls are the clip nodes of bigger boxes.
func (p *parser) readGoldSrcModels() error {
	data, err := p.lump(LumpModels)
	if err != nil {
		return err
	}
	p.file.models, err = records(data, "model", goldSrcModelSize, func(r record) (Model, error) {
		mins, vecErr := r.vec(0)
		if vecErr != nil {
			return Model{}, vecErr
		}
		maxs, vecErr := r.vec(12)
		if vecErr != nil {
			return Model{}, vecErr
		}
		m := newModel(mins, maxs, r.i32(36))

		return m, p.checkChild(m.HeadNode, len(p.file.nodes))
	})
	if err == nil && len(p.file.models) == 0 {
		err = stderrors.New("model lump is empty")
	}

	return err
}

// readDisplacements resolves every displacement to world-space vertices.
func (p *parser) readDisplacements() error {
	data, err := p.lump(LumpDispInfo)
	if err != nil || len(data) == 0 {
		return err
	}
	src, err := p.readDispSource()
	if err != nil {
		return err
	}

	// used guards against many records sharing one run of vertices.
	used := 0
	p.file.displacements, err = records(data, "dispinfo", 176, func(r record) (Displacement, error) {
		d, dispErr := src.displacement(r)
		if used += len(d.Verts); dispErr == nil && used > len(src.field) {
			dispErr = stderrors.New("displacements use more vertices than the lump holds")
		}

		return d, dispErr
	})

	return err
}

// readDispSource reads the lumps that displacements refer to.
func (p *parser) readDispSource() (*dispSource, error) {
	data, err := p.lump(LumpVertexes)
	if err != nil {
		return nil, err
	}
	verts, err := records(data, "vertex", 12, func(r record) (Vec3, error) { return r.vec(0) })
	if err != nil {
		return nil, err
	}

	if data, err = p.lump(LumpEdges); err != nil {
		return nil, err
	}
	edges, err := records(data, "edge", 4, func(r record) ([2]uint16, error) {
		return [2]uint16{r.u16(0), r.u16(2)}, nil
	})
	if err != nil {
		return nil, err
	}

	if data, err = p.lump(LumpSurfEdges); err != nil {
		return nil, err
	}
	surfEdges, err := records(data, "surfedge", 4, func(r record) (int32, error) { return r.i32(0), nil })
	if err != nil {
		return nil, err
	}

	if data, err = p.lump(LumpFaces); err != nil {
		return nil, err
	}
	faces, err := records(data, "face", 56, func(r record) (dispFace, error) {
		return newDispFace(r.i32(4), r.i16(8)), nil
	})
	if err != nil {
		return nil, err
	}

	if data, err = p.lump(LumpDispVerts); err != nil {
		return nil, err
	}
	field, err := records(data, "dispvert", 20, func(r record) (dispVert, error) {
		dir, vecErr := r.vec(0)
		dist := r.f32(12)
		if vecErr == nil && !(Vec3{X: dist}).Valid() {
			vecErr = fmt.Errorf("invalid distance %g", dist)
		}

		return newDispVert(dir, dist), vecErr
	})
	if err != nil {
		return nil, err
	}

	return newDispSource(verts, edges, surfEdges, faces, field), nil
}

// readStaticProps reads the static prop game lump. The game lump as a whole is
// never compressed; its sub-lumps are, each on its own, and their offsets are
// relative to the file.
func (p *parser) readStaticProps() error {
	info := p.file.lumps[LumpGameLump]
	if info.Length < 4 {
		return nil
	}

	dir := p.data[info.Offset : info.Offset+info.Length]
	count := int64(int32(binary.LittleEndian.Uint32(dir)))
	if count < 0 || 4+count*16 > int64(len(dir)) {
		return fmt.Errorf("%w: game lump: %d entries do not fit in %d bytes", ErrMalformed, count, len(dir))
	}

	for i := range int(count) {
		e := record(dir[4+i*16 : 4+i*16+16])
		if e.u32(0) != gameLumpStaticProps {
			continue
		}

		flags, offset, length := e.u16(4), int64(e.i32(8)), int64(e.i32(12))
		if offset < 0 || length < 0 || offset > int64(len(p.data)) {
			return fmt.Errorf("%w: static prop lump: invalid range %d+%d", ErrMalformed, offset, length)
		}

		// For compressed sub-lumps the length is the original size, and the
		// LZMA header carries the packed one.
		if flags&gameLumpFlagCompressed != 0 && length > 0 {
			data, err := p.decompress(p.data[offset:])
			if err != nil {
				return fmt.Errorf("%w: static prop lump: %w", ErrMalformed, err)
			}

			return p.parseStaticProps(data)
		}
		if offset+length > int64(len(p.data)) {
			return fmt.Errorf("%w: static prop lump: range %d+%d is outside the file", ErrMalformed, offset, length)
		}

		return p.parseStaticProps(p.data[offset : offset+length])
	}

	return nil
}

// parseStaticProps reads the model names, skips the leaf list and reads the props.
func (p *parser) parseStaticProps(data []byte) error {
	if len(data) == 0 {
		return nil
	}

	raw, data, err := p.counted(data, "model names", staticPropNameLength)
	if err != nil {
		return err
	}
	names, err := records(raw, "static prop name", staticPropNameLength, func(r record) (string, error) {
		name, _, _ := bytes.Cut(r, []byte{0})

		return string(name), nil
	})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrMalformed, err)
	}

	if _, data, err = p.counted(data, "leaf indexes", 2); err != nil {
		return err
	}

	// The record size depends on the lump version, and TF2 maps use several.
	// The fields read here sit at the same offsets in all of them.
	if len(data) < 4 {
		return fmt.Errorf("%w: static prop lump: truncated prop count", ErrMalformed)
	}
	n := int64(int32(binary.LittleEndian.Uint32(data)))
	data = data[4:]
	if n == 0 {
		return nil
	}
	if n < 0 || int64(len(data))%n != 0 || int64(len(data))/n < staticPropMinSize {
		return fmt.Errorf("%w: static prop lump: %d bytes do not divide into %d props", ErrMalformed, len(data), n)
	}

	p.file.staticProps, err = records(data, "static prop", len(data)/int(n), func(r record) (StaticProp, error) {
		model := int(r.u16(24))
		if model >= len(names) {
			return StaticProp{}, fmt.Errorf("model %d is out of range", model)
		}
		origin, vecErr := r.vec(0)
		if vecErr != nil {
			return StaticProp{}, vecErr
		}
		angles, vecErr := r.vec(12)

		return newStaticProp(names[model], origin, angles, r[staticPropSolidOffset]), vecErr
	})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrMalformed, err)
	}

	return nil
}

// counted splits off an array prefixed with its int32 length.
func (p *parser) counted(data []byte, what string, size int64) (items, rest []byte, err error) {
	if len(data) < 4 {
		return nil, nil, fmt.Errorf("%w: static prop lump: truncated count of %s", ErrMalformed, what)
	}
	n := int64(int32(binary.LittleEndian.Uint32(data)))
	if n < 0 || 4+n*size > int64(len(data)) {
		return nil, nil, fmt.Errorf("%w: static prop lump: %d %s do not fit", ErrMalformed, n, what)
	}

	return data[4 : 4+n*size], data[4+n*size:], nil
}
