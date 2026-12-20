package geom

import (
	stderrors "errors"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestBuilder_SortsWorldBrushesByWhatTheyAre(t *testing.T) {
	file, _ := parse(t, bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}},
		Boxes: []bsptest.Box{
			{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}},
			{Mins: bsptest.Vec{-256, -256, 0}, Maxs: bsptest.Vec{-200, 256, 100}, Contents: bsptest.PlayerClip},
			{Mins: bsptest.Vec{0, 0, 0}, Maxs: bsptest.Vec{100, 100, 30}, Contents: bsptest.Water},
			{Mins: bsptest.Vec{-256, -256, 500}, Maxs: bsptest.Vec{256, 256, 516}, Sky: true},
		},
		Hills: []bsptest.Hill{{X: 300, Y: 0, Size: 64, Height: 20}},
	})
	b := newBuilder(file, Options{}, newScene())
	if err := b.build(); err != nil {
		t.Fatal(err)
	}
	if s := b.stats; s.WorldBrushes != 3 || s.ClipBrushes != 2 || s.WaterBrushes != 1 || s.Triangles != 32 {
		t.Errorf("stats = %+v", s)
	}
	flags := map[Flags]int{}
	for _, br := range b.scene.brushes {
		flags[br.flags]++
	}
	if flags[0] != 1 || flags[Invisible] != 1 || flags[Water] != 1 || flags[Invisible|Sky] != 1 {
		t.Errorf("brush flags = %v", flags)
	}
}

func TestBuilder_KeepsOnlyBrushEntitiesThatStay(t *testing.T) {
	entity := func(model int, keys ...string) []string {
		return append([]string{"model", "*" + string(rune('0'+model))}, keys...)
	}
	file, _ := parse(t, bsptest.Map{
		Entities: [][]string{
			{"classname", "worldspawn", "OnTrigger", "toggled,Disable,,0,-1"},
			entity(1, "classname", "func_brush"),
			entity(2, "classname", "func_door"),
			entity(3, "classname", "func_brush", "Solidity", "1"),
			entity(4, "classname", "func_wall_toggle", "spawnflags", "1"),
			entity(5, "classname", "func_wall", "targetname", "toggled"),
			entity(6, "classname", "func_wall", "parentname", "cart"),
			entity(7, "classname", "trigger_hurt", "damage", "1000"),
			entity(8, "classname", "func_door", "targetname", "keep"),
			entity(9, "classname", "func_brush", "targetname", "Drop"),
		},
		Boxes: func() []bsptest.Box {
			out := []bsptest.Box{{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}}}
			for m := 1; m <= 9; m++ {
				out = append(out, bsptest.Box{Mins: bsptest.Vec{float32(m * 20), 0, 0}, Maxs: bsptest.Vec{float32(m*20 + 10), 10, 10}, Model: m})
			}
			return out
		}(),
	})
	b := newBuilder(file, Options{Include: []string{"KEEP"}, Ignore: []string{"drop"}}, newScene())
	if err := b.build(); err != nil {
		t.Fatal(err)
	}
	if s := b.stats; s.BrushEntities != 2 || s.EntityBrushes != 2 || s.LethalVolumes != 1 || len(s.Skipped) != 2 {
		t.Errorf("stats = %+v", s)
	}
}

func TestBuilder_AddsPropsThatStayPut(t *testing.T) {
	prop := func(keys ...string) []string {
		// Keys come first, as the first of a repeated key wins.
		return append(keys, "classname", "prop_dynamic", "model", "models/x.mdl")
	}
	file, library := parse(t, bsptest.Map{
		Entities: [][]string{
			{"classname", "worldspawn"},
			prop(), prop("solid", "0"), prop("parentname", "cart"), prop("modelscale", "2"),
			prop("targetname", "Door"), prop("targetname", "gate"), prop("targetname", "still"),
			prop("model", "models/missing.mdl"),
			{"classname", "logic_relay", "OnTrigger", "door,SetAnimation,open,0,-1"},
		},
		Boxes: []bsptest.Box{{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}}},
		Props: []bsptest.Prop{{}, {NotSolid: true}, {Solid: bsptest.SolidBBox, Angles: bsptest.Vec{0, 45, 0}}, {Model: "models/none.mdl"}},
	})
	b := newBuilder(file, Options{Models: library, Ignore: []string{"gate"}}, newScene())
	if err := b.build(); err != nil {
		t.Fatal(err)
	}
	if s := b.stats.Props; s.Static != 2 || s.Dynamic != 2 || s.Moving != 3 || len(s.Missing) != 2 || s.Hulls != 4 {
		t.Errorf("props = %+v", s)
	}
}

func TestBuilder_CountsPropsAsMissingWithoutALibrary(t *testing.T) {
	file, _ := parse(t, bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}},
		Boxes:    []bsptest.Box{{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}}},
		Props:    []bsptest.Prop{{Origin: bsptest.Vec{1, 2, 3}}},
	})
	b := newBuilder(file, Options{}, newScene())
	if err := b.build(); err != nil {
		t.Fatal(err)
	}
	if m := b.stats.Props.Missing; len(m) != 1 || m[0] != (bsp.Vec3{X: 1, Y: 2, Z: 3}) {
		t.Errorf("Missing = %v", m)
	}
}

func TestBuilder_ReportsDamagedModelsOnce(t *testing.T) {
	file, _ := parse(t, bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}},
		Boxes:    []bsptest.Box{{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}}},
		Props:    []bsptest.Prop{{Model: "models/bad.mdl"}, {Model: "models/bad.mdl", Origin: bsptest.Vec{5, 0, 0}}},
	})
	library, err := modelsWith(map[string][]byte{"models/bad.mdl": []byte("nope")})
	if err != nil {
		t.Fatal(err)
	}
	b := newBuilder(file, Options{Models: library}, newScene())
	if err = b.build(); err != nil {
		t.Fatal(err)
	}
	if d := b.stats.Props.Damaged; len(d) != 1 {
		t.Errorf("Damaged = %v", d)
	}
}

func TestBuilder_CapsTheWorkOnProps(t *testing.T) {
	file, library := parse(t, bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}},
		Boxes:    []bsptest.Box{{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}}},
	})
	b := newBuilder(file, Options{Models: library}, newScene())
	b.hullWork = maxHullWork
	if _, err := b.addProp("models/x.mdl", bsp.SolidVPhysics, bsp.Vec3{}, bsp.Vec3{}); !stderrors.Is(err, ErrTooDetailed) {
		t.Errorf("addProp() = %v, want ErrTooDetailed", err)
	}
	b.hullWork, b.sides = 0, maxSides
	if _, err := b.addProp("models/x.mdl", bsp.SolidVPhysics, bsp.Vec3{}, bsp.Vec3{}); !stderrors.Is(err, ErrTooDetailed) {
		t.Errorf("addProp() = %v, want ErrTooDetailed for sides", err)
	}
	if placed, err := b.addProp("models/x.mdl", 3, bsp.Vec3{}, bsp.Vec3{}); placed || err != nil {
		t.Errorf("addProp(solid 3) = %t, %v, want it skipped", placed, err)
	}
}

func TestBuilder_ListedMatchesClassOrName(t *testing.T) {
	b := newBuilder(nil, Options{}, newScene())
	list := []string{"Func_Door", "gate"}
	if !b.listed(list, "func_door", "") || !b.listed(list, "func_brush", "gate") || b.listed(list, "func_brush", "") || b.listed(nil, "func_door", "") {
		t.Error("listed() is wrong")
	}
}

func TestBuilder_CarvesGoldSrcMapsFromTheirTrees(t *testing.T) {
	entity := func(model int, keys ...string) []string {
		return append([]string{"model", "*" + string(rune('0'+model))}, keys...)
	}
	m := goldSrcRoom
	m.Entities = [][]string{
		{"classname", "worldspawn"},
		{"classname", "trigger_once", "target", "toggled"},
		{"classname", "multi_manager", "targetname", "mm", "broken#1", "0.5"},
		entity(1, "classname", "func_wall", "targetname", "toggled"),
		entity(2, "classname", "func_wall_toggle", "targetname", "toggled"),
		entity(3, "classname", "func_breakable", "targetname", "broken"),
		entity(4, "classname", "trigger_hurt", "dmg", "1000"),
		entity(5, "classname", "trigger_hurt", "dmg", "1000", "spawnflags", "2"),
		entity(6, "classname", "func_door", "angles", "0 90 0"),
	}
	for model := 1; model <= 6; model++ {
		m.Boxes = append(m.Boxes, bsptest.Box{Mins: bsptest.Vec{float32(model * 20), 0, 0}, Maxs: bsptest.Vec{float32(model*20 + 10), 10, 10}, Model: model})
	}
	b := newBuilder(parseGoldSrc(t, m), Options{}, newScene())
	if err := b.build(); err != nil {
		t.Fatal(err)
	}
	s := b.stats
	if !s.Hull0Only || s.WorldBrushes == 0 || s.WaterBrushes == 0 || s.DroppedCells != 0 {
		t.Errorf("world stats = %+v", s)
	}
	// The fired func_wall only changes texture; the toggle and the breakable go.
	if s.BrushEntities != 1 || s.EntityBrushes != 1 || s.LethalVolumes != 1 || len(s.Skipped) != 2 {
		t.Errorf("entity stats = %+v", s)
	}
	flags := map[Flags]int{}
	for _, br := range b.scene.brushes {
		flags[br.flags]++
	}
	if flags[Sky] == 0 || flags[Water] == 0 || flags[Lethal] != 1 || flags[0] == 0 {
		t.Errorf("brush flags = %v", flags)
	}
}
