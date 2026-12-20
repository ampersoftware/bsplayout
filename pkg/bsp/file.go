package bsp

import (
	"fmt"
	"slices"
)

// maxTreeWork caps the leaf brush references followed for all models together.
// Leaves may overlap, so a small file can describe endless work.
const maxTreeWork = 32 << 20

var _ File = (*file)(nil)

func newFile() *file {
	return &file{modelBrushes: make(map[int][]int)}
}

// file is a parsed map.
type file struct {
	engine   Engine
	version  int
	revision int
	lumps    [LumpCount]LumpInfo

	entities      []Entity
	planes        []Plane
	nodes         []Node
	leafs         []Leaf
	leafBrushes   []uint16
	brushes       []Brush
	brushSides    []BrushSide
	texInfos      []TexInfo
	models        []Model
	displacements []Displacement
	staticProps   []StaticProp
	pak           []byte

	staticPropErr, pakErr error

	// modelBrushes remembers the results of ModelBrushes, treeWork their cost.
	modelBrushes map[int][]int
	treeWork     int
}

func (f *file) Engine() Engine                { return f.engine }
func (f *file) Version() int                  { return f.version }
func (f *file) Revision() int                 { return f.revision }
func (f *file) Lumps() [LumpCount]LumpInfo    { return f.lumps }
func (f *file) Entities() []Entity            { return f.entities }
func (f *file) Planes() []Plane               { return f.planes }
func (f *file) Nodes() []Node                 { return f.nodes }
func (f *file) Leafs() []Leaf                 { return f.leafs }
func (f *file) LeafBrushes() []uint16         { return f.leafBrushes }
func (f *file) Brushes() []Brush              { return f.brushes }
func (f *file) BrushSides() []BrushSide       { return f.brushSides }
func (f *file) TexInfos() []TexInfo           { return f.texInfos }
func (f *file) Models() []Model               { return f.models }
func (f *file) Displacements() []Displacement { return f.displacements }
func (f *file) StaticProps() []StaticProp     { return f.staticProps }
func (f *file) Pak() []byte                   { return f.pak }
func (f *file) StaticPropError() error        { return f.staticPropErr }
func (f *file) PakError() error               { return f.pakErr }

func (f *file) ModelBrushes(model int) ([]int, error) {
	if model < 0 || model >= len(f.models) {
		return nil, fmt.Errorf("model %d is out of range", model)
	}

	if out, ok := f.modelBrushes[model]; ok {
		return out, nil
	}

	seenNode := make(map[int32]bool)
	seenBrush := make(map[int]bool)
	stack := []int32{f.models[model].HeadNode}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		// A well-formed tree never visits a node twice. Skipping repeats makes
		// a cyclic one terminate.
		if seenNode[n] {
			continue
		}
		seenNode[n] = true

		if n >= 0 {
			if int(n) >= len(f.nodes) {
				return nil, fmt.Errorf("%w: model %d: node %d is out of range", ErrMalformed, model, n)
			}
			stack = append(stack, f.nodes[n].Children[0], f.nodes[n].Children[1])
			continue
		}

		leaf := int(-(int64(n) + 1))
		if leaf >= len(f.leafs) {
			return nil, fmt.Errorf("%w: model %d: leaf %d is out of range", ErrMalformed, model, leaf)
		}
		first, end := int(f.leafs[leaf].FirstLeafBrush), int(f.leafs[leaf].FirstLeafBrush)+int(f.leafs[leaf].NumLeafBrushes)
		if end > len(f.leafBrushes) {
			return nil, fmt.Errorf("%w: leaf %d: leafbrushes %d..%d are out of range", ErrMalformed, leaf, first, end)
		}
		if f.treeWork += end - first; f.treeWork > maxTreeWork {
			return nil, fmt.Errorf("%w: model %d: leaves refer to too many brushes", ErrMalformed, model)
		}
		for _, b := range f.leafBrushes[first:end] {
			if int(b) >= len(f.brushes) {
				return nil, fmt.Errorf("%w: leaf %d: brush %d is out of range", ErrMalformed, leaf, b)
			}
			seenBrush[int(b)] = true
		}
	}

	out := make([]int, 0, len(seenBrush))
	for b := range seenBrush {
		out = append(out, b)
	}
	slices.Sort(out)
	f.modelBrushes[model] = out

	return out, nil
}
