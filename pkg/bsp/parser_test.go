package bsp

import (
	"encoding/binary"
	stderrors "errors"
	"strings"
	"testing"
)

func TestParser_RejectsMalformedInput(t *testing.T) {
	// field returns the place of a directory value: 0 offset, 1 length, 2
	// version, 3 uncompressed size.
	field := func(data []byte, lump, field int) []byte { return data[8+lump*16+field*4:] }
	// content returns the start of a lump.
	content := func(data []byte, lump int) []byte {
		return data[binary.LittleEndian.Uint32(field(data, lump, 0)):]
	}
	put := binary.LittleEndian.PutUint32

	for name, tc := range map[string]struct {
		damage func(d []byte) []byte
		want   string
	}{
		"empty":            {func(d []byte) []byte { return nil }, "only 0 bytes"},
		"short header":     {func(d []byte) []byte { return d[:headerSize-1] }, "not a BSP file"},
		"signature":        {func(d []byte) []byte { d[0] = 'X'; return d }, "signature"},
		"version":          {func(d []byte) []byte { d[4] = 21; return d }, "version 21"},
		"negative offset":  {func(d []byte) []byte { put(field(d, LumpPlanes, 0), 0x80000000); return d }, "outside"},
		"negative length":  {func(d []byte) []byte { put(field(d, LumpPlanes, 1), 0xffffffff); return d }, "outside"},
		"offset overflow":  {func(d []byte) []byte { put(field(d, LumpPlanes, 0), 0x7fffffff); return d }, "outside"},
		"truncated":        {func(d []byte) []byte { return d[:headerSize+10] }, "outside"},
		"not compressed":   {func(d []byte) []byte { put(field(d, LumpPlanes, 3), 100); return d }, "LZMA"},
		"partial record":   {func(d []byte) []byte { put(field(d, LumpPlanes, 1), 19); return d }, "multiple of 20"},
		"no entities":      {func(d []byte) []byte { put(field(d, LumpEntities, 1), 0); return d }, "entity lump is empty"},
		"entity syntax":    {func(d []byte) []byte { content(d, LumpEntities)[0] = '}'; return d }, "unexpected end"},
		"no models":        {func(d []byte) []byte { put(field(d, LumpModels, 1), 0); return d }, "model lump is empty"},
		"leaf version":     {func(d []byte) []byte { put(field(d, LumpLeafs, 2), 9); return d }, "version 9"},
		"NaN plane":        {func(d []byte) []byte { put(content(d, LumpPlanes), 0x7fc00000); return d }, "invalid vector"},
		"infinite plane":   {func(d []byte) []byte { put(content(d, LumpPlanes)[12:], 0x7f800000); return d }, "invalid distance"},
		"zero normal":      {func(d []byte) []byte { put(content(d, LumpPlanes), 0); return d }, "length 0"},
		"plane index":      {func(d []byte) []byte { content(d, LumpBrushSides)[1] = 0xff; return d }, "out of range"},
		"side index":       {func(d []byte) []byte { put(content(d, LumpBrushes), 17); return d }, "out of range"},
		"side count":       {func(d []byte) []byte { put(content(d, LumpBrushes)[4:], 0x7fffffff); return d }, "out of range"},
		"string offset":    {func(d []byte) []byte { put(content(d, LumpTexDataStringTable), 0xffffffff); return d }, "out of range"},
		"texture name":     {func(d []byte) []byte { put(content(d, LumpTexData)[12:], 2); return d }, "out of range"},
		"texdata index":    {func(d []byte) []byte { put(content(d, LumpTexInfo)[68:], 2); return d }, "out of range"},
		"model vector":     {func(d []byte) []byte { put(content(d, LumpModels)[16:], 0x7f800000); return d }, "invalid vector"},
		"disp power":       {func(d []byte) []byte { put(content(d, LumpDispInfo)[20:], 31); return d }, "power 31"},
		"disp vertices":    {func(d []byte) []byte { put(content(d, LumpDispInfo)[12:], 1); return d }, "out of range"},
		"disp face":        {func(d []byte) []byte { content(d, LumpDispInfo)[36] = 1; return d }, "out of range"},
		"face edges":       {func(d []byte) []byte { content(d, LumpFaces)[8] = 3; return d }, "3 edges"},
		"surfedge index":   {func(d []byte) []byte { put(content(d, LumpFaces)[4:], 1); return d }, "out of range"},
		"smallest edge":    {func(d []byte) []byte { put(content(d, LumpSurfEdges), 0x80000000); return d }, "out of range"},
		"edge vertex":      {func(d []byte) []byte { content(d, LumpEdges)[0] = 200; return d }, "out of range"},
		"disp vertex dist": {func(d []byte) []byte { put(content(d, LumpDispVerts)[12:], 0x7f7fffff); return d }, "invalid distance"},
		"vertex":           {func(d []byte) []byte { put(content(d, LumpVertexes), 0x7f800000); return d }, "invalid vector"},
	} {
		_, err := newParser(tc.damage(sample(false)), defaultDecompressedLimit).parse()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want one with %q", name, err, tc.want)
		}
		if !stderrors.Is(err, ErrNotBSP) && !stderrors.Is(err, ErrUnsupported) && !stderrors.Is(err, ErrMalformed) {
			t.Errorf("%s: error %v is not one of the package's sentinels", name, err)
		}
	}
}

func TestParser_CapsTheTotalDecompressedSize(t *testing.T) {
	data := sample(true)
	if _, err := newParser(data, 1<<20).parse(); err != nil {
		t.Fatal(err)
	}
	if _, err := newParser(data, 1000).parse(); !stderrors.Is(err, ErrMalformed) || !strings.Contains(err.Error(), "limit") {
		t.Errorf("parse() = %v, want the limit to be hit", err)
	}
}

func TestParser_KeepsTheMapWhenStaticPropsAreDamaged(t *testing.T) {
	data := sample(false)
	dir := binary.LittleEndian.Uint32(data[8+LumpGameLump*16:])
	binary.LittleEndian.PutUint32(data[dir+4+8:], 0x7fffffff)
	f, err := newParser(data, defaultDecompressedLimit).parse()
	if err != nil {
		t.Fatal(err)
	}
	if !stderrors.Is(f.StaticPropError(), ErrMalformed) || len(f.StaticProps()) != 0 {
		t.Errorf("StaticPropError() = %v, %d props", f.StaticPropError(), len(f.StaticProps()))
	}
}

func TestParser_RejectsStaticPropLumpsThatDoNotAddUp(t *testing.T) {
	p := newParser(nil, 0)
	for name, data := range map[string][]byte{
		"no name count":  {1, 0},
		"too many names": binary.LittleEndian.AppendUint32(nil, 9),
		"no leaf count":  append(binary.LittleEndian.AppendUint32(nil, 0), 1),
		"no prop count":  append(binary.LittleEndian.AppendUint32(nil, 0), 0, 0, 0, 0),
		"uneven props":   append(binary.LittleEndian.AppendUint32(nil, 0), 0, 0, 0, 0, 3, 0, 0, 0, 1, 2),
	} {
		if err := p.parseStaticProps(data); !stderrors.Is(err, ErrMalformed) {
			t.Errorf("%s: parseStaticProps() = %v, want ErrMalformed", name, err)
		}
	}
	if err := p.parseStaticProps(nil); err != nil {
		t.Errorf("parseStaticProps(nil) = %v, want an empty lump to be fine", err)
	}
}

func TestParser_CountedSplitsOffALengthPrefixedArray(t *testing.T) {
	data := append(binary.LittleEndian.AppendUint32(nil, 2), 1, 2, 3, 4, 5)
	items, rest, err := newParser(nil, 0).counted(data, "pairs", 2)
	if err != nil || string(items) != "\x01\x02\x03\x04" || string(rest) != "\x05" {
		t.Errorf("counted() = % x, % x, %v", items, rest, err)
	}
}

func TestParser_ReadsVersionZeroLeaves(t *testing.T) {
	// A version 0 leaf is 56 bytes; build a map whose leaf lump is rewritten.
	data := sample(false)
	field := func(lump, f int) []byte { return data[8+lump*16+f*4:] }
	offset := binary.LittleEndian.Uint32(field(LumpLeafs, 0))
	old := data[offset : offset+32]
	leaf := append(append([]byte{}, old...), make([]byte, 24)...)
	data = append(data, make([]byte, -len(data)&3)...)
	binary.LittleEndian.PutUint32(field(LumpLeafs, 0), uint32(len(data)))
	binary.LittleEndian.PutUint32(field(LumpLeafs, 1), 56)
	binary.LittleEndian.PutUint32(field(LumpLeafs, 2), 0)
	data = append(data, leaf...)

	f, err := newParser(data, defaultDecompressedLimit).parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Leafs()) != 1 || f.Leafs()[0] != newLeaf(ContentsSolid, 0, 2) {
		t.Errorf("Leafs() = %v", f.Leafs())
	}
}

func TestParser_ReadsTheTreesOfAGoldSrcMap(t *testing.T) {
	f, err := newParser(goldSrcSample(), defaultDecompressedLimit).parse()
	if err != nil {
		t.Fatal(err)
	}
	if f.Engine() != GoldSrc || f.Version() != 30 || len(f.Entities()) != 3 || len(f.Models()) != 2 {
		t.Fatalf("engine %d, version %d, %d entities, %d models", f.Engine(), f.Version(), len(f.Entities()), len(f.Models()))
	}
	if len(f.Brushes()) != 0 || len(f.StaticProps()) != 0 || len(f.Pak()) != 0 {
		t.Errorf("%d brushes, %d props, %d pak bytes, want none", len(f.Brushes()), len(f.StaticProps()), len(f.Pak()))
	}
	if m := f.Models()[1]; m.Mins != (Vec3{-8, -8, 0}) || m.Maxs != (Vec3{8, 8, 64}) || m.HeadNode < 0 {
		t.Errorf("model 1 = %+v", m)
	}

	// Walking the world tree from a point inside each box finds its contents.
	find := func(p Vec3) int32 {
		n := f.Models()[0].HeadNode
		for n >= 0 {
			node := f.Nodes()[n]
			plane := f.Planes()[node.Plane]
			side := 0
			if plane.Normal.Dot(p) < plane.Dist {
				side = 1
			}
			n = node.Children[side]
		}

		return f.Leafs()[-n-1].Contents
	}
	for p, want := range map[Vec3]int32{
		{0, 0, -8}: GoldSrcContentsSolid, {0, 0, 520}: GoldSrcContentsSky, {150, 150, 16}: GoldSrcContentsWater,
		{0, 0, 100}: GoldSrcContentsEmpty,
	} {
		if got := find(p); got != want {
			t.Errorf("contents at %v = %d, want %d", p, got, want)
		}
	}
}

func TestParser_RejectsMalformedGoldSrcMaps(t *testing.T) {
	// content returns the start of a lump.
	content := func(data []byte, lump int) []byte { return data[binary.LittleEndian.Uint32(data[4+lump*8:]):] }
	put := binary.LittleEndian.PutUint32
	for name, tc := range map[string]struct {
		damage func(d []byte) []byte
		want   string
	}{
		"lump range":   {func(d []byte) []byte { put(d[4+LumpNodes*8+4:], 0x7fffffff); return d }, "outside"},
		"node plane":   {func(d []byte) []byte { put(content(d, LumpNodes), 9999); return d }, "plane 9999 is out of range"},
		"node child":   {func(d []byte) []byte { content(d, LumpNodes)[4], content(d, LumpNodes)[5] = 0, 0x7f; return d }, "node 32512 is out of range"},
		"node leaf":    {func(d []byte) []byte { content(d, LumpNodes)[4], content(d, LumpNodes)[5] = 0x00, 0x80; return d }, "leaf 32767 is out of range"},
		"head node":    {func(d []byte) []byte { put(content(d, LumpModels)[36:], 9999); return d }, "node 9999 is out of range"},
		"no leaves":    {func(d []byte) []byte { put(d[4+LumpLeafs*8+4:], 0); return d }, "leaf lump is empty"},
		"node size":    {func(d []byte) []byte { put(d[4+LumpNodes*8+4:], 23); return d }, "multiple of 24"},
		"model vector": {func(d []byte) []byte { put(content(d, LumpModels)[16:], 0x7f800000); return d }, "invalid vector"},
	} {
		_, err := newParser(tc.damage(goldSrcSample()), defaultDecompressedLimit).parse()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want one with %q", name, err, tc.want)
		}
		if !stderrors.Is(err, ErrMalformed) {
			t.Errorf("%s: error %v is not ErrMalformed", name, err)
		}
	}
}
