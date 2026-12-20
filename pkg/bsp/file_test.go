package bsp

import (
	stderrors "errors"
	"slices"
	"testing"
)

func TestFile_ModelBrushesWalksTheTreeOfEachModel(t *testing.T) {
	f, err := newParser(sample(false), defaultDecompressedLimit).parse()
	if err != nil {
		t.Fatal(err)
	}
	for model, want := range [][]int{{0, 1}, {2}} {
		if got, brushErr := f.ModelBrushes(model); brushErr != nil || !slices.Equal(got, want) {
			t.Errorf("ModelBrushes(%d) = %v, %v, want %v", model, got, brushErr, want)
		}
	}
	first, _ := f.ModelBrushes(0)
	second, _ := f.ModelBrushes(0)
	if &first[0] != &second[0] {
		t.Error("ModelBrushes() did not reuse its result")
	}
}

func TestFile_ModelBrushesRejectsBadTrees(t *testing.T) {
	build := func(models []Model, nodes []Node, leafs []Leaf, leafBrushes []uint16) *file {
		f := newFile()
		f.models, f.nodes, f.leafs, f.leafBrushes = models, nodes, leafs, leafBrushes
		return f
	}
	for name, f := range map[string]*file{
		"node":      build([]Model{{HeadNode: 5}}, nil, nil, nil),
		"leaf":      build([]Model{{HeadNode: -5}}, nil, nil, nil),
		"min leaf":  build([]Model{{HeadNode: -1 << 31}}, nil, nil, nil),
		"leafbrush": build([]Model{{HeadNode: -1}}, nil, []Leaf{newLeaf(0, 0, 1)}, nil),
		"brush":     build([]Model{{HeadNode: -1}}, nil, []Leaf{newLeaf(0, 0, 1)}, []uint16{3}),
	} {
		if _, err := f.ModelBrushes(0); !stderrors.Is(err, ErrMalformed) {
			t.Errorf("%s: ModelBrushes() = %v, want ErrMalformed", name, err)
		}
	}
}

func TestFile_ModelBrushesEndsOnCyclicTrees(t *testing.T) {
	f := newFile()
	f.models, f.nodes = []Model{{}}, []Node{newNode(0, 0, 0)}
	if got, err := f.ModelBrushes(0); err != nil || len(got) != 0 {
		t.Errorf("ModelBrushes() = %v, %v", got, err)
	}
	if _, err := f.ModelBrushes(1); err == nil {
		t.Error("a missing model was walked")
	}
	if _, err := f.ModelBrushes(-1); err == nil {
		t.Error("a negative model was walked")
	}
}

func TestFile_ModelBrushesCapsOverlappingLeaves(t *testing.T) {
	const depth = 2000
	f := newFile()
	f.models, f.brushes, f.leafBrushes = []Model{{}}, make([]Brush, 1), make([]uint16, 1<<16)
	for i := range int32(depth) {
		f.nodes = append(f.nodes, newNode(0, i+1, -i-1))
		f.leafs = append(f.leafs, newLeaf(0, 0, 1<<16-1))
	}
	if _, err := f.ModelBrushes(0); !stderrors.Is(err, ErrMalformed) {
		t.Errorf("ModelBrushes() = %v, want the work cap to be hit", err)
	}
}
