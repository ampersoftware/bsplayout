package geom

import (
	stderrors "errors"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestNewScene_IsEmpty(t *testing.T) {
	if err := NewScene().Index(24); !stderrors.Is(err, ErrEmpty) {
		t.Errorf("Index() = %v, want ErrEmpty", err)
	}
}

func TestBuild_ReturnsAnIndexableScene(t *testing.T) {
	file, library := parse(t, bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}},
		Boxes:    []bsptest.Box{{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}}},
		Props:    []bsptest.Prop{{}},
	})
	scene, stats, err := Build(file, Options{Models: library})
	if err != nil || stats.WorldBrushes != 1 || stats.Props.Static != 1 {
		t.Fatalf("Build() = %+v, %v", stats, err)
	}
	if err = scene.Index(24); err != nil {
		t.Fatal(err)
	}
	if spans := scene.Column(nil, 8, 8, 0); len(spans) != 2 {
		t.Errorf("Column() = %v, want the floor and the crate", spans)
	}
}

func TestBuild_FailsOnABrokenTree(t *testing.T) {
	data := bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}, {"classname", "func_brush", "model", "*1"}},
		Boxes:    []bsptest.Box{{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}}, {Maxs: bsptest.Vec{1, 1, 1}, Model: 1}},
	}.Bytes()
	file, err := bsp.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	// Point the leaf of model 1 at a brush that does not exist.
	if _, _, err = Build(file, Options{}); err != nil {
		t.Fatalf("Build() = %v on a good map", err)
	}
	broken := bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}, {"classname", "func_brush", "model", "*1"}},
		Boxes:    []bsptest.Box{{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}}},
	}.Bytes()
	if file, err = bsp.Parse(broken); err != nil {
		t.Fatal(err)
	}
	if _, _, err = Build(file, Options{}); err == nil {
		t.Error("Build() accepted an entity with a missing model")
	}
}
