package layout

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	stderrors "errors"
	"image"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/entities"
	"github.com/ampersoftware/bsplayout/pkg/walk"
)

func TestGenerate_FindsTheReachableEntitiesAndWarnsAboutTheRest(t *testing.T) {
	r := generate(t, arena(false))
	d := r.Document

	// The floor plus the margin, so neither the skybox nor the roof count.
	if w := d.World; w.Min.X > -512-60 || w.Min.X < -512-100 || w.Max.X < 1024+60 || w.Max.X > 1024+100 || w.Max.Y > 256+100 {
		t.Errorf("world bounds %+v", w)
	}
	if d.World.Min.Z != 0 || d.World.Max.Z != 0 {
		t.Errorf("floors from %g to %g", d.World.Min.Z, d.World.Max.Z)
	}
	if b := r.Image.Bounds(); b.Dx() != d.Image.Width || b.Dy() != d.Image.Height || d.Image.File != "layout.png" {
		t.Errorf("image is %v, document says %+v", b, d.Image)
	}
	if d.SchemaVersion != SchemaVersion || d.Map != "arena" {
		t.Errorf("header = %d, %q", d.SchemaVersion, d.Map)
	}

	reach := map[string]Reach{}
	for _, e := range d.Entities {
		reach[e.Class+" "+e.Team+" "+e.Name] = e.Reach
	}
	for key, want := range map[string]Reach{
		"info_player_teamspawn red ":         ReachSpawn,
		"info_player_teamspawn blue ":        ReachSpawn,
		"team_control_point neutral cp_mid":  ReachSpawn,
		"team_control_point neutral cp_lost": ReachNone,
		"item_healthkit_medium neutral ":     ReachSeed,
	} {
		if got, ok := reach[key]; !ok || got != want {
			t.Errorf("%q is %q, want %q (have %v)", key, got, want, reach)
		}
	}

	codes := map[string]string{}
	for _, w := range d.Warnings {
		codes[w.Code] = w.Message
	}
	if !strings.Contains(codes["control_point_unreachable"], "cp_lost") {
		t.Errorf("warnings = %v", d.Warnings)
	}
	if codes["health_isolated"] == "" || codes["prop_models_missing"] == "" {
		t.Errorf("warnings = %v", d.Warnings)
	}
}

func TestGenerate_DrawsAlignedPixels(t *testing.T) {
	r := generate(t, arena(false))
	at := func(x, y float64) (p image.Point, alpha uint32, light uint32) {
		px := r.Document.Transform.Apply(bsp.Vec3{X: x, Y: y})
		p = image.Pt(int(px.X), int(px.Y))
		red, _, _, a := r.Image.At(p.X, p.Y).RGBA()

		return p, a, red
	}

	p, a, floor := at(-300, 100)
	if a != 0xffff {
		t.Errorf("floor at %v has alpha %x", p, a)
	}
	if _, margin, _ := at(-570, 300); margin != 0 {
		t.Errorf("the margin has alpha %x", margin)
	}
	// The wall between the rooms is dark, the doorway in it is not, as doors
	// are left out. The clip wall is not drawn either.
	if wp, _, wall := at(0, 150); wall >= floor/2 {
		t.Errorf("wall at %v is as light as the floor: %x, %x", wp, wall, floor)
	}
	if dp, _, door := at(0, 0); door < floor*3/4 {
		t.Errorf("doorway at %v is dark: %x, %x", dp, door, floor)
	}
	if cp, ca, clip := at(604, 100); ca != 0xffff || clip < floor*3/4 {
		t.Errorf("clip wall at %v is visible: %x, alpha %x", cp, clip, ca)
	}
}

// TestGenerate_OutputMatchesTheRecordedFingerprint guards against changes to
// the output that no other test notices. The fingerprints are of the pixels
// and the JSON, not of the PNG, which depends on the Go version. When a change
// to the output is intended, update them and say so in the changelog.
func TestGenerate_OutputMatchesTheRecordedFingerprint(t *testing.T) {
	fingerprint := func(r *Result) string {
		var buf bytes.Buffer
		buf.Write(r.Image.(*image.NRGBA).Pix)
		if err := json.NewEncoder(&buf).Encode(r.Document); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(buf.Bytes())

		return hex.EncodeToString(sum[:])
	}
	if got := fingerprint(generate(t, arena(false))); got != "70ce0a35bc5b32476de161d584096eed7337b2ba95f3145af6dd0d259173bc8c" {
		t.Errorf("arena fingerprint = %s", got)
	}
	if got := fingerprint(generateWithModels(t, crateRoom())); got != "d908006ea14cc8f1ea6c7ab664fdbf2eccf353f2f033e85833f20c7c3b8d545e" {
		t.Errorf("crate room fingerprint = %s", got)
	}
}

func TestGenerate_IsDeterministic(t *testing.T) {
	encode := func(data []byte) []byte {
		r := generate(t, data)
		var buf bytes.Buffer
		buf.Write(r.Image.(*image.NRGBA).Pix)
		if err := json.NewEncoder(&buf).Encode(r.Document); err != nil {
			t.Fatal(err)
		}

		return buf.Bytes()
	}
	want := encode(arena(false))
	for range 5 {
		if !bytes.Equal(encode(arena(false)), want) {
			t.Fatal("two runs differ")
		}
	}
	if !bytes.Equal(encode(arena(true)), want) {
		t.Error("compressing the map changes the result")
	}
}

func TestGenerate_FailsWithoutUsableFloor(t *testing.T) {
	for name, m := range map[string]bsptest.Map{
		"no geometry": {Entities: [][]string{{"classname", "worldspawn"}}},
		"no seeds": {
			Entities: [][]string{{"classname", "worldspawn"}},
			Boxes:    []bsptest.Box{{Mins: v(0, 0, 0), Maxs: v(64, 64, 64)}},
		},
	} {
		if _, err := Generate("x", parse(t, m.Bytes()), nil, 8, DefaultConfig()); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	noSeeds := bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}, {"classname", "info_player_teamspawn", "origin", "5000 0 0"}},
		Boxes:    []bsptest.Box{{Mins: v(0, 0, 0), Maxs: v(64, 64, 64)}},
	}
	if _, err := Generate("x", parse(t, noSeeds.Bytes()), nil, 8, DefaultConfig()); !stderrors.Is(err, ErrNoSeeds) {
		t.Errorf("a spawn off the floor: %v, want ErrNoSeeds", err)
	}
}

func TestGenerate_StartsFromObjectivesAndExtraSeedsWithoutSpawns(t *testing.T) {
	m := bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}},
		Boxes:    []bsptest.Box{{Mins: v(-256, -256, -16), Maxs: v(256, 256, 0)}},
	}
	config := DefaultConfig()
	config.ExtraSeeds = [][3]float64{{0, 0, 10}}
	r, err := Generate("x", parse(t, m.Bytes()), nil, 8, config)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Document.Warnings) != 1 || r.Document.Warnings[0].Code != "no_spawns" {
		t.Errorf("warnings = %v", r.Document.Warnings)
	}
	if r.Document.Entities == nil || r.Document.Tracks == nil {
		t.Error("empty lists are written as null")
	}
}

func TestGenerate_StandsObjectsOnProps(t *testing.T) {
	r := generateWithModels(t, crateRoom())
	d := r.Document
	if r.Scene.Props.Static != 1 || len(d.Warnings) != 0 {
		t.Errorf("props %+v, warnings %v", r.Scene.Props, d.Warnings)
	}
	if z := d.World.Max.Z; math.Abs(z-40) > 0.01 {
		t.Errorf("the highest floor is at %g", z)
	}
	if z := d.World.Min.Z; z != 0 {
		t.Errorf("the lowest floor is at %g", z)
	}
	// The control point is sunk into the crate and must not land below the map.
	if cp := d.Entities[1]; cp.Reach != ReachSpawn || cp.Floor == nil || math.Abs(*cp.Floor-40) > 0.01 {
		t.Errorf("control point: %+v", cp)
	}
	if len(d.Tracks) != 1 || len(d.Tracks[0].Points) != 2 || !d.Tracks[0].Payload {
		t.Errorf("tracks = %+v", d.Tracks)
	}
	if r.Grid == nil || r.Floors == nil || r.Floors.Width() != d.Image.Width {
		t.Error("the result lacks the grid or the floors")
	}
}

// TestGenerate_SurvivesDamage overwrites a few values of a valid map at a time.
// Most results still parse, which random input hardly ever does.
func TestGenerate_SurvivesDamage(t *testing.T) {
	original := arena(false)
	config := DefaultConfig()
	config.UnitsPerPixel = 32
	random := rand.New(rand.NewPCG(1, 2))
	special := []uint32{0, 1, 0xffffffff, 0x7fffffff, 0x80000000, 0x7f800000, 0x7fc00000, 0x47000000, 0xc7000000}
	parsed := 0
	for range 2000 {
		data := bytes.Clone(original)
		for range 1 + random.IntN(3) {
			// Lumps are aligned to 4 bytes, and so are most of their fields.
			at := (8 + random.IntN(len(data)-12)) &^ 3
			value := special[random.IntN(len(special))]
			if random.IntN(2) == 0 {
				value = random.Uint32()
			}
			binary.LittleEndian.PutUint32(data[at:], value)
		}
		file, err := bsp.Parse(data)
		if err != nil {
			continue
		}
		parsed++
		_, _ = Generate("damaged", file, nil, 32, config)
	}
	if parsed < 100 {
		t.Errorf("only %d damaged maps got past the parser", parsed)
	}
}

// FuzzGenerate checks that whatever the parser accepts cannot crash the rest.
func FuzzGenerate(f *testing.F) {
	f.Add(arena(false))
	f.Add(counterStrikeRoom())
	f.Fuzz(func(t *testing.T, data []byte) {
		file, err := bsp.Parse(data)
		if err != nil {
			return
		}
		config := DefaultConfig()
		config.UnitsPerPixel = 32
		_, _ = Generate("fuzz", file, nil, 32, config)
	})
}

func TestDefaultConfig_IsValid(t *testing.T) {
	c := DefaultConfig()
	if err := c.Validate(); err != nil || c.UnitsPerPixel != 4 || c.Margin != 64 || c.JumpHeight != 0 {
		t.Errorf("DefaultConfig() = %+v, %v", c, err)
	}
}

func TestLoadConfig_ReadsOverridesAndRejectsMistakes(t *testing.T) {
	for content, want := range map[string]string{
		`{"margin": 100, "ignore_entities": ["gate"]}`: "",
		`{"margn": 100}`:                    "unknown field",
		`{"margin": -1}`:                    "margin",
		`{"units_per_pixel": 0}`:            "units_per_pixel",
		`{"jump_height": 5000}`:             "jump_height",
		`{"jump_height": 10}`:               "jump_height",
		`{"margin": 100, "jump_height": 0}`: "",
		`{"extra_seeds": [[1e30, 0, 0]]}`:   "extra seed",
		`{} {}`:                             "unexpected data",
		`[`:                                 "unexpected EOF",
	} {
		path := filepath.Join(t.TempDir(), "c.json")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		c, err := LoadConfig(path)
		switch {
		case want == "" && (err != nil || c.Margin != 100 || c.UnitsPerPixel != 4):
			t.Errorf("%s: %+v, %v", content, c, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("%s: error = %v, want %q", content, err, want)
		}
	}
	if _, err := LoadConfig(filepath.Join(t.TempDir(), "missing.json")); !stderrors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing file: %v", err)
	}
}

func TestGenerate_LaysOutGoldSrcMapsWithTheirOwnPlayer(t *testing.T) {
	file := parse(t, counterStrikeRoom())
	r, err := Generate("cs", file, nil, 8, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	d := r.Document
	if len(d.Warnings) != 2 || d.Warnings[0].Code != "bomb_site_isolated" || d.Warnings[1].Code != "player_clips_missing" {
		t.Errorf("warnings = %+v", d.Warnings)
	}
	if r.Grid.Player() != walk.GoldSrcPlayer() {
		t.Errorf("player = %+v", r.Grid.Player())
	}
	if len(d.Entities) != 3 {
		t.Fatalf("entities = %+v", d.Entities)
	}
	ct, terrorist, bomb := d.Entities[0], d.Entities[1], d.Entities[2]
	if ct.Team != entities.CounterTerrorists || terrorist.Team != entities.Terrorists || ct.Reach != ReachSpawn || terrorist.Reach != ReachSpawn {
		t.Errorf("spawns = %+v, %+v", ct, terrorist)
	}
	// The bomb site is on the ledge, which the flood starts from as a seed.
	if bomb.Type != entities.BombSite || bomb.Reach != ReachSeed || bomb.Floor == nil || math.Abs(*bomb.Floor-66) > 0.01 {
		t.Errorf("bomb site = %+v", bomb)
	}

	// A higher jump gets onto the ledge from the spawns.
	config := DefaultConfig()
	config.JumpHeight = 72
	if r, err = Generate("cs", file, nil, 8, config); err != nil {
		t.Fatal(err)
	}
	if bomb = r.Document.Entities[2]; bomb.Reach != ReachSpawn {
		t.Errorf("bomb site with a 72 unit jump = %+v", bomb)
	}
}
