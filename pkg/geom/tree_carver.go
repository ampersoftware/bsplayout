package geom

import (
	"fmt"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/models"
)

const (
	// cellMargin is how far the cells of a tree reach past its model's bounds.
	// Leaves outside the map are solid in GoldSrc and would never end.
	cellMargin = 16
	// weldDistance is how close the corners that faces of a cell share must
	// come to count as one.
	weldDistance = 0.05
)

func newTreeCarver(file bsp.File, s *scene) *treeCarver {
	return &treeCarver{file: file, scene: s}
}

// treeCarver turns the leaves of a GoldSrc model's point hull tree into convex
// solids. A leaf is bounded by the planes on the way to it from the root, and
// the corners of that cell become a hull, so that it grows by the player's box
// with the edge planes compiled brushes would carry.
type treeCarver struct {
	file  bsp.File
	scene *scene
	// work counts the plane pairs clipped, against the limit given to carve.
	work, limit int
	// seen marks the nodes of the tree being walked.
	seen map[int32]bool
	// bounds are the planes that close off the cells of the current model.
	bounds []bsp.Plane
	origin bsp.Vec3
	// flags says what a leaf's contents become, and false for nothing.
	flags func(contents int32) (Flags, bool)
	// cells counts the solids added, dropped those with no volume.
	cells, dropped int
}

// carve adds the cells of a model, placed at origin, to the scene. It fails
// when the work so far passes limit or the tree is not a tree.
func (c *treeCarver) carve(model int, origin bsp.Vec3, limit int, flags func(contents int32) (Flags, bool)) error {
	models := c.file.Models()
	if model < 0 || model >= len(models) {
		return fmt.Errorf("%w: model %d is out of range", bsp.ErrMalformed, model)
	}
	m := models[model]
	lo, hi := m.Mins.Sub(bsp.Vec3{X: cellMargin, Y: cellMargin, Z: cellMargin}), m.Maxs.Add(bsp.Vec3{X: cellMargin, Y: cellMargin, Z: cellMargin})
	c.bounds = []bsp.Plane{
		{Normal: bsp.Vec3{X: 1}, Dist: hi.X}, {Normal: bsp.Vec3{X: -1}, Dist: -lo.X},
		{Normal: bsp.Vec3{Y: 1}, Dist: hi.Y}, {Normal: bsp.Vec3{Y: -1}, Dist: -lo.Y},
		{Normal: bsp.Vec3{Z: 1}, Dist: hi.Z}, {Normal: bsp.Vec3{Z: -1}, Dist: -lo.Z},
	}
	c.origin, c.limit, c.flags, c.seen = origin, limit, flags, make(map[int32]bool)

	return c.walk(m.HeadNode, make([]bsp.Plane, 0, 64))
}

// walk visits a node or leaf with the planes, facing out, that bound it.
func (c *treeCarver) walk(child int32, path []bsp.Plane) error {
	if child < 0 {
		leaf := -(int64(child) + 1)
		leafs := c.file.Leafs()
		if leaf >= int64(len(leafs)) {
			return fmt.Errorf("%w: leaf %d is out of range", bsp.ErrMalformed, leaf)
		}
		if flags, ok := c.flags(leafs[leaf].Contents); ok {
			return c.cell(path, flags)
		}

		return nil
	}

	nodes, planes := c.file.Nodes(), c.file.Planes()
	if int(child) >= len(nodes) || nodes[child].Plane < 0 || int(nodes[child].Plane) >= len(planes) {
		return fmt.Errorf("%w: node %d is out of range or has no plane", bsp.ErrMalformed, child)
	}
	if c.seen[child] {
		return fmt.Errorf("%w: node %d is reached twice", bsp.ErrMalformed, child)
	}
	c.seen[child] = true

	n, p := nodes[child], planes[nodes[child].Plane]
	// The front child lies where n·x >= dist, which faces out as -n·x <= -dist.
	if err := c.walk(n.Children[0], append(path, bsp.Plane{Normal: p.Normal.Scale(-1), Dist: -p.Dist})); err != nil {
		return err
	}

	return c.walk(n.Children[1], append(path, p))
}

// cell adds the solid inside the planes of a leaf.
func (c *treeCarver) cell(path []bsp.Plane, flags Flags) error {
	planes := append(path[:len(path):len(path)], c.bounds...)
	if c.work += len(planes) * len(planes); c.work > c.limit {
		return fmt.Errorf("%w: the BSP trees are too deep", ErrTooDetailed)
	}

	hull := models.Hull{}
	for i, p := range planes {
		w := newWinding(p, 4*maxWorld)
		for j, q := range planes {
			if j != i && w != nil {
				w = w.clip(q)
			}
		}
		if w == nil {
			continue
		}
		corners := make([]int, len(w))
		for k, v := range w {
			corners[k] = c.weld(&hull, v)
		}
		for k := 2; k < len(corners); k++ {
			if corners[0] != corners[k-1] && corners[k-1] != corners[k] && corners[k] != corners[0] {
				hull.Triangles = append(hull.Triangles, [3]int{corners[0], corners[k-1], corners[k]})
			}
		}
	}

	if len(hull.Triangles) < 4 || c.scene.AddHull(hull, c.origin, bsp.Vec3{}, flags) == 0 {
		c.dropped++

		return nil
	}
	c.cells++

	return nil
}

// weld returns the index of a corner in the hull, adding it unless one lies
// within weldDistance.
func (c *treeCarver) weld(h *models.Hull, v bsp.Vec3) int {
	for i, p := range h.Points {
		if d := p.Sub(v); d.Dot(d) < weldDistance*weldDistance {
			return i
		}
	}
	h.Points = append(h.Points, v)

	return len(h.Points) - 1
}
