package bsp

import "github.com/ampersoftware/bsplayout/internal/bsptest"

// goldSrcSample returns a GoldSrc map with a floor, a sky, water and a brush
// entity.
func goldSrcSample() []byte {
	return bsptest.GoldSrcMap{
		Entities: [][]string{
			{"classname", "worldspawn"},
			{"classname", "info_player_start", "origin", "16 32 37"},
			{"classname", "func_wall", "model", "*1"},
		},
		Boxes: []bsptest.Box{
			{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}},
			{Mins: bsptest.Vec{-256, -256, 512}, Maxs: bsptest.Vec{256, 256, 528}, Sky: true},
			{Mins: bsptest.Vec{100, 100, 0}, Maxs: bsptest.Vec{200, 200, 32}, Contents: bsptest.Water},
			{Mins: bsptest.Vec{-8, -8, 0}, Maxs: bsptest.Vec{8, 8, 64}, Model: 1},
		},
	}.Bytes()
}

// sample returns a map that uses every lump the parser reads.
func sample(compress bool) []byte {
	return bsptest.Map{
		Entities: [][]string{
			{"classname", "worldspawn"},
			{"classname", "info_player_teamspawn", "origin", "16 32 1", "TeamNum", "2"},
			{"classname", "func_brush", "model", "*1", "origin", "0 0 8"},
		},
		Boxes: []bsptest.Box{
			{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}},
			{Mins: bsptest.Vec{-256, -256, 512}, Maxs: bsptest.Vec{256, 256, 528}, Sky: true},
			{Mins: bsptest.Vec{-8, -8, 0}, Maxs: bsptest.Vec{8, 8, 64}, Model: 1},
		},
		Hills: []bsptest.Hill{{X: 300, Y: 100, Size: 128, Z: 10, Height: 40}},
		Props: []bsptest.Prop{
			{Origin: bsptest.Vec{1, 2, 3}},
			{Origin: bsptest.Vec{4, 5, 6}, Angles: bsptest.Vec{0, 90, 0}, Model: "models/barrel.mdl", Solid: bsptest.SolidBBox},
		},
		Pak:      bsptest.Zip(map[string][]byte{"readme.txt": []byte("hi")}),
		Compress: compress,
	}.Bytes()
}
