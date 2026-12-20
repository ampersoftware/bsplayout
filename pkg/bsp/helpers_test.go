package bsp

import (
	"bytes"
	stderrors "errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
)

func TestParse_ReadsEveryLumpOfAPlainAndACompressedMap(t *testing.T) {
	for name, compress := range map[string]bool{"plain": false, "compressed": true} {
		f, err := Parse(sample(compress))
		if err != nil {
			t.Fatalf("%s: Parse() = %v", name, err)
		}
		if f.Version() != 20 || f.Revision() != 7 {
			t.Errorf("%s: version %d, revision %d", name, f.Version(), f.Revision())
		}
		if len(f.Entities()) != 3 || len(f.Brushes()) != 3 || len(f.BrushSides()) != 18 || len(f.Planes()) != 18 {
			t.Errorf("%s: %d entities, %d brushes, %d sides, %d planes", name, len(f.Entities()), len(f.Brushes()), len(f.BrushSides()), len(f.Planes()))
		}
		if len(f.Models()) != 2 || len(f.Leafs()) != 2 || len(f.LeafBrushes()) != 3 || len(f.Displacements()) != 1 {
			t.Errorf("%s: %d models, %d leafs, %d leaf brushes, %d displacements", name, len(f.Models()), len(f.Leafs()), len(f.LeafBrushes()), len(f.Displacements()))
		}
		if len(f.Pak()) == 0 || f.PakError() != nil || f.StaticPropError() != nil {
			t.Errorf("%s: pak %d bytes, errors %v, %v", name, len(f.Pak()), f.PakError(), f.StaticPropError())
		}
		if got := f.Lumps()[LumpPlanes].Compressed(); got != compress {
			t.Errorf("%s: plane lump compressed = %t", name, got)
		}
	}
}

func TestParse_ResolvesMaterialsAndPlanes(t *testing.T) {
	f, err := Parse(sample(false))
	if err != nil {
		t.Fatal(err)
	}
	if want := []TexInfo{{0, "dev/floor"}, {SurfSky, "tools/toolsskybox"}}; len(f.TexInfos()) != 2 || f.TexInfos()[0] != want[0] || f.TexInfos()[1] != want[1] {
		t.Errorf("TexInfos() = %v, want %v", f.TexInfos(), want)
	}
	if p := f.Planes()[1]; p != (Plane{Vec3{-1, 0, 0}, 256}) {
		t.Errorf("plane 1 = %v", p)
	}
	if v, ok := f.Entities()[1].Vec("ORIGIN"); !ok || v != (Vec3{16, 32, 1}) {
		t.Errorf("origin = %v, %v", v, ok)
	}
	if b := f.Brushes()[1]; b.Contents != ContentsSolid || b.NumSides != 6 || b.FirstSide != 6 {
		t.Errorf("brush 1 = %+v", b)
	}
}

func TestParse_ReadsStaticPropsWithTheirModelsAndSolidity(t *testing.T) {
	f, err := Parse(sample(true))
	if err != nil {
		t.Fatal(err)
	}
	want := []StaticProp{
		{Model: "models/crate.mdl", Origin: Vec3{1, 2, 3}, Solid: SolidVPhysics},
		{Model: "models/barrel.mdl", Origin: Vec3{4, 5, 6}, Angles: Vec3{0, 90, 0}, Solid: SolidBBox},
	}
	got := f.StaticProps()
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("StaticProps() = %+v, want %+v", got, want)
	}
}

func TestParse_ClassifiesWhatIsWrong(t *testing.T) {
	version := sample(false)
	version[4] = 21
	for name, tc := range map[string]struct {
		data []byte
		want error
	}{
		"empty":     {nil, ErrNotBSP},
		"junk":      {bytes.Repeat([]byte("junk"), 1000), ErrNotBSP},
		"version":   {version, ErrUnsupported},
		"truncated": {sample(false)[:headerSize+10], ErrMalformed},
	} {
		if _, err := Parse(tc.data); !stderrors.Is(err, tc.want) {
			t.Errorf("%s: Parse() = %v, want %v", name, err, tc.want)
		}
	}
}

func TestOpen_ReadsAMapFromDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.bsp")
	if err := os.WriteFile(path, sample(true), 0o600); err != nil {
		t.Fatal(err)
	}
	if f, err := Open(path); err != nil || len(f.Entities()) != 3 {
		t.Errorf("Open() = %v, %v", f, err)
	}
}

func TestOpen_RefusesWhatIsNotARegularFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(dir); err == nil {
		t.Error("a directory was opened as a map")
	}
	if _, err := Open(filepath.Join(dir, "missing.bsp")); !stderrors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open(missing) = %v, want fs.ErrNotExist", err)
	}
}

func TestUnpackLZMA_UnpacksAStreamWithSeparateProperties(t *testing.T) {
	want := bytes.Repeat([]byte("payload "), 64)
	packed := bsptest.Compress(want)
	got, err := UnpackLZMA([5]byte(packed[12:17]), packed[17:], uint32(len(want)))
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("UnpackLZMA() = %q, %v", got, err)
	}
	if _, err = UnpackLZMA([5]byte(packed[12:17]), packed[17:20], uint32(len(want))); err == nil {
		t.Error("a truncated stream was unpacked")
	}
}

// FuzzParse checks that whatever the parser accepts is safe to use.
func FuzzParse(f *testing.F) {
	f.Add(sample(false))
	f.Add(sample(true))
	f.Add(goldSrcSample())
	f.Fuzz(func(t *testing.T, data []byte) {
		parsed, err := newParser(data, 4<<20).parse()
		if err != nil {
			return
		}
		for i := range min(len(parsed.Models()), 16) {
			_, _ = parsed.ModelBrushes(i)
		}
		for _, d := range parsed.Displacements() {
			for _, tri := range d.Triangles() {
				_, _, _ = d.Verts[tri[0]], d.Verts[tri[1]], d.Verts[tri[2]]
			}
		}
		for _, e := range parsed.Entities() {
			_, _ = e.Vec("origin")
			_, _ = e.ModelIndex(), e.Int("TeamNum", 0)
		}
	})
}
