package geom

import (
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/models"
)

// boxPlanes returns the outward planes of an axis-aligned box.
func boxPlanes(mins, maxs bsp.Vec3) []bsp.Plane {
	return []bsp.Plane{
		{Normal: bsp.Vec3{X: 1}, Dist: maxs.X}, {Normal: bsp.Vec3{X: -1}, Dist: -mins.X},
		{Normal: bsp.Vec3{Y: 1}, Dist: maxs.Y}, {Normal: bsp.Vec3{Y: -1}, Dist: -mins.Y},
		{Normal: bsp.Vec3{Z: 1}, Dist: maxs.Z}, {Normal: bsp.Vec3{Z: -1}, Dist: -mins.Z},
	}
}

// parse writes and parses a map. Models gets a solid 16 unit box model as
// models/crate.mdl and models/x.mdl in its pak.
func parse(t *testing.T, m bsptest.Map) (bsp.File, models.Library) {
	t.Helper()
	box := bsptest.Box{Maxs: bsptest.Vec{16, 16, 16}}
	mdl, phy := bsptest.MDL(box.Mins, box.Maxs), bsptest.PHY(box)
	m.Pak = bsptest.Zip(map[string][]byte{"models/crate.mdl": mdl, "models/crate.phy": phy, "models/x.mdl": mdl, "models/x.phy": phy})
	file, err := bsp.Parse(m.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	library, err := models.Open(file.Pak(), "")
	if err != nil {
		t.Fatal(err)
	}

	return file, library
}

// parseGoldSrc writes and parses a GoldSrc map.
func parseGoldSrc(t *testing.T, m bsptest.GoldSrcMap) bsp.File {
	t.Helper()
	file, err := bsp.Parse(m.Bytes())
	if err != nil {
		t.Fatal(err)
	}

	return file
}

// goldSrcRoom is a floor under a sky, with a pool and a pillar.
var goldSrcRoom = bsptest.GoldSrcMap{
	Entities: [][]string{{"classname", "worldspawn"}},
	Boxes: []bsptest.Box{
		{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}},
		{Mins: bsptest.Vec{-256, -256, 500}, Maxs: bsptest.Vec{256, 256, 516}, Sky: true},
		{Mins: bsptest.Vec{100, 100, 0}, Maxs: bsptest.Vec{200, 200, 30}, Contents: bsptest.Water},
		{Mins: bsptest.Vec{-100, -100, 0}, Maxs: bsptest.Vec{-50, -50, 200}},
	},
}

// everySolid makes every solid leaf of a GoldSrc tree a plain solid.
func everySolid(contents int32) (Flags, bool) { return 0, contents == bsp.GoldSrcContentsSolid }

// modelsWith returns a library of a pak with the given files.
func modelsWith(files map[string][]byte) (models.Library, error) {
	return models.Open(bsptest.Zip(files), "")
}
