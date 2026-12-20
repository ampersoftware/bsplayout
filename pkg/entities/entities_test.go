package entities

import (
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// parse writes a map with the given entities and two brush models, a small box
// as model 1 and a larger one as model 2, and parses it.
func parse(t *testing.T, entities ...[]string) bsp.File {
	t.Helper()
	file, err := bsp.Parse(bsptest.Map{
		Entities: append([][]string{{"classname", "worldspawn"}}, entities...),
		Boxes: []bsptest.Box{
			{Mins: bsptest.Vec{-64, -64, -16}, Maxs: bsptest.Vec{64, 64, 0}},
			{Mins: bsptest.Vec{-8, -8, 0}, Maxs: bsptest.Vec{8, 8, 16}, Model: 1},
			{Mins: bsptest.Vec{0, 0, 0}, Maxs: bsptest.Vec{100, 50, 20}, Model: 2},
		},
	}.Bytes())
	if err != nil {
		t.Fatal(err)
	}

	return file
}

// parseGoldSrc writes a GoldSrc map with the given entities and the same
// models as parse, and parses it.
func parseGoldSrc(t *testing.T, entities ...[]string) bsp.File {
	t.Helper()
	file, err := bsp.Parse(bsptest.GoldSrcMap{
		Entities: append([][]string{{"classname", "worldspawn"}}, entities...),
		Boxes: []bsptest.Box{
			{Mins: bsptest.Vec{-64, -64, -16}, Maxs: bsptest.Vec{64, 64, 0}},
			{Mins: bsptest.Vec{-8, -8, 0}, Maxs: bsptest.Vec{8, 8, 16}, Model: 1},
			{Mins: bsptest.Vec{0, 0, 0}, Maxs: bsptest.Vec{100, 50, 20}, Model: 2},
		},
	}.Bytes())
	if err != nil {
		t.Fatal(err)
	}

	return file
}
