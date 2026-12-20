package layout

import (
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/models"
	"github.com/ampersoftware/bsplayout/pkg/surface"
)

// v shortens test positions.
func v(x, y, z float32) bsptest.Vec { return bsptest.Vec{x, y, z} }

// arena is two rooms joined by a door, with a closed roof, a clip wall that
// shuts off the east end and a 3D skybox far away.
func arena(compress bool) []byte {
	return bsptest.Map{
		Entities: [][]string{
			{"classname", "worldspawn"},
			{"classname", "sky_camera", "origin", "4000 4000 10"},
			{"classname", "info_player_teamspawn", "origin", "-400 0 1", "TeamNum", "2"},
			{"classname", "info_player_teamspawn", "origin", "400 0 1", "TeamNum", "3"},
			{"classname", "team_control_point", "origin", "100 200 0", "targetname", "cp_mid"},
			{"classname", "team_control_point", "origin", "0 3000 0", "targetname", "cp_lost"},
			{"classname", "item_healthkit_medium", "origin", "800 0 4"},
			{"classname", "func_door", "model", "*1", "origin", "0 0 0"},
		},
		Boxes: []bsptest.Box{
			{Mins: v(-512, -256, -16), Maxs: v(1024, 256, 0)},
			{Mins: v(-528, -256, 0), Maxs: v(-512, 256, 256)},
			{Mins: v(1024, -256, 0), Maxs: v(1040, 256, 256)},
			{Mins: v(-512, 256, 0), Maxs: v(1024, 272, 256)},
			{Mins: v(-512, -272, 0), Maxs: v(1024, -256, 256)},
			{Mins: v(-512, -256, 256), Maxs: v(1024, 256, 272)},
			{Mins: v(-8, -256, 0), Maxs: v(8, -32, 256)},
			{Mins: v(-8, 32, 0), Maxs: v(8, 256, 256)},
			{Mins: v(600, -256, 0), Maxs: v(608, 256, 256), Contents: bsptest.PlayerClip},
			{Mins: v(3800, 3800, -16), Maxs: v(4200, 4200, 0)},
			{Mins: v(-8, -32, 0), Maxs: v(8, 32, 256), Model: 1},
		},
		Props:    []bsptest.Prop{{Origin: v(-200, 0, 0)}},
		Compress: compress,
	}.Bytes()
}

// counterStrikeRoom is a closed GoldSrc room with both spawns and a bomb site
// on a ledge 66 units high: above the 63 a GoldSrc player jumps, below the 72
// of TF2.
func counterStrikeRoom() []byte {
	return bsptest.GoldSrcMap{
		Entities: [][]string{
			{"classname", "worldspawn"},
			{"classname", "info_player_start", "origin", "-400 0 37"},
			{"classname", "info_player_deathmatch", "origin", "0 0 37"},
			{"classname", "func_bomb_target", "model", "*1"},
		},
		Boxes: []bsptest.Box{
			{Mins: v(-512, -256, -16), Maxs: v(512, 256, 0)},
			{Mins: v(-528, -272, 0), Maxs: v(-512, 272, 256)},
			{Mins: v(512, -272, 0), Maxs: v(528, 272, 256)},
			{Mins: v(-528, 256, 0), Maxs: v(528, 272, 256)},
			{Mins: v(-528, -272, 0), Maxs: v(528, -256, 256)},
			{Mins: v(-528, -272, 256), Maxs: v(528, 272, 272), Sky: true},
			{Mins: v(200, -256, 0), Maxs: v(512, 256, 66)},
			{Mins: v(300, -100, 66), Maxs: v(400, 100, 130), Model: 1},
		},
	}.Bytes()
}

// crateRoom is one closed room with a crate prop in the middle, a control point
// sunk into it, a payload track, water and a hill.
func crateRoom() []byte {
	crate := bsptest.Box{Mins: v(-64, -64, 0), Maxs: v(64, 64, 40)}

	return bsptest.Map{
		Entities: [][]string{
			{"classname", "info_player_teamspawn", "origin", "-400 0 1", "TeamNum", "2"},
			{"classname", "team_control_point", "origin", "0 0 20", "targetname", "cp"},
			{"classname", "path_track", "targetname", "a", "target", "b", "origin", "-300 0 0"},
			{"classname", "path_track", "targetname", "b", "origin", "300 0 0"},
			{"classname", "team_train_watcher", "start_node", "a", "goal_node", "b"},
			{"classname", "item_ammopack_small", "origin", "200 100 0"},
		},
		Boxes: []bsptest.Box{
			{Mins: v(-512, -256, -16), Maxs: v(512, 256, 0)},
			{Mins: v(-2048, -2048, -216), Maxs: v(2048, 2048, -200)},
			{Mins: v(-528, -272, 0), Maxs: v(-512, 272, 256)},
			{Mins: v(512, -272, 0), Maxs: v(528, 272, 256)},
			{Mins: v(-528, 256, 0), Maxs: v(528, 272, 256)},
			{Mins: v(-528, -272, 0), Maxs: v(528, -256, 256)},
			{Mins: v(100, 100, 0), Maxs: v(200, 200, 30), Contents: bsptest.Water},
		},
		Hills: []bsptest.Hill{{X: 300, Y: -200, Size: 128, Z: 0, Height: 40}},
		Props: []bsptest.Prop{{}},
		Pak: bsptest.Zip(map[string][]byte{
			"models/crate.mdl": bsptest.MDL(crate.Mins, crate.Maxs), "models/crate.phy": bsptest.PHY(crate),
		}),
	}.Bytes()
}

// parse reads a test map.
func parse(t testing.TB, data []byte) bsp.File {
	t.Helper()
	file, err := bsp.Parse(data)
	if err != nil {
		t.Fatal(err)
	}

	return file
}

// generate runs the pipeline on a map without models.
func generate(t testing.TB, data []byte) *Result {
	t.Helper()
	r, err := Generate("arena", parse(t, data), nil, 8, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}

	return r
}

// generateWithModels runs the pipeline with the models packed into the map.
func generateWithModels(t testing.TB, data []byte) *Result {
	t.Helper()
	file := parse(t, data)
	library, err := models.Open(file.Pak(), "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Generate("props", file, library, 8, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}

	return r
}

// frame is a surface.Map without levels.
type frame struct{ unit, minX, maxY float64 }

func (f frame) Unit() float64                   { return f.unit }
func (f frame) MinX() float64                   { return f.minX }
func (f frame) MaxY() float64                   { return f.maxY }
func (f frame) Width() int                      { return 500 }
func (f frame) Height() int                     { return 300 }
func (f frame) Levels(int, int) []surface.Level { return nil }
func (f frame) Top(int, int) *surface.Level     { return nil }
func (f frame) Near(int, int, float32) *surface.Level {
	return nil
}

func (f frame) Center(x, y int) (float64, float64) {
	return f.minX + (float64(x)+0.5)*f.unit, f.maxY - (float64(y)+0.5)*f.unit
}

func (f frame) ToPixel(wx, wy float64) (float64, float64) {
	return (wx - f.minX) / f.unit, (f.maxY - wy) / f.unit
}
