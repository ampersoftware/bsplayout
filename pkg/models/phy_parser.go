package models

import (
	stderrors "errors"
	"fmt"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// Struct sizes of the physics mesh. The file holds a phyheader_t and then one
// compactsurfaceheader_t and IVP_Compact_Surface per solid, as documented for
// the IVP physics engine that Source uses (public/phyfile.h).
const (
	phyHeaderSize     = 16
	surfaceHeaderSize = 28
	surfaceSize       = 48
	ledgeNodeSize     = 28
	ledgeSize         = 16
	ledgeTriangleSize = 16
	ledgePointSize    = 16

	// unitsPerMeter converts from IVP, which works in meters
	// (METERS_PER_INCH in public/vphysics_interface.h).
	unitsPerMeter = 1 / 0.0254

	// maxTriangles caps the triangles of one model. Pieces may overlap in the
	// file, so a small one can describe endless work.
	maxTriangles = 1 << 20
)

func newPHYParser(data []byte) *phyParser {
	return &phyParser{file: blob(data)}
}

// phyParser reads the convex pieces of a physics mesh.
type phyParser struct {
	file blob
	// data is the first solid, once found.
	data      blob
	hulls     []Hull
	triangles int
}

// parse returns the convex pieces. The engine only uses the first solid for
// props; more than one means a ragdoll or a breakable.
func (p *phyParser) parse() ([]Hull, error) {
	data := p.file
	if len(data) < phyHeaderSize {
		return nil, stderrors.New("physics mesh is truncated")
	}
	headerSize, solids := int64(data.i32(0)), data.i32(8)
	if headerSize < phyHeaderSize || headerSize > int64(len(data)) {
		return nil, fmt.Errorf("invalid header size %d", headerSize)
	}
	if solids <= 0 {
		return nil, nil
	}
	data = data[headerSize:]
	if len(data) < 4 {
		return nil, stderrors.New("physics mesh is truncated")
	}
	size := int64(data.i32(0))
	if size < 0 || size > int64(len(data)-4) {
		return nil, fmt.Errorf("solid of %d bytes does not fit", size)
	}
	data = data[4 : 4+size]

	// Old files lack the header with the VPHY tag.
	if len(data) >= surfaceHeaderSize && string(data[:4]) == "VPHY" {
		if kind := data.u16(6); kind != 0 {
			return nil, fmt.Errorf("unsupported collision type %d", kind)
		}
		data = data[surfaceHeaderSize:]
	}
	if len(data) < surfaceSize {
		return nil, stderrors.New("solid is truncated")
	}

	p.data = data
	// The tree splits space; its leaves hold the convex pieces.
	nodes := []int64{int64(data.i32(32))}
	for visited := 0; len(nodes) > 0; visited++ {
		node := nodes[len(nodes)-1]
		nodes = nodes[:len(nodes)-1]
		if visited > len(data)/ledgeNodeSize {
			return nil, stderrors.New("the tree of pieces has a cycle")
		}
		b, err := p.at(node, ledgeNodeSize)
		if err != nil {
			return nil, err
		}
		if right := int64(b.i32(0)); right != 0 {
			nodes = append(nodes, node+right, node+ledgeNodeSize)

			continue
		}
		if err = p.readLedge(node + int64(b.i32(4))); err != nil {
			return nil, err
		}
	}

	return p.hulls, nil
}

// at returns a range of the solid.
func (p *phyParser) at(offset, size int64) (blob, error) {
	if offset < 0 || offset+size > int64(len(p.data)) {
		return nil, fmt.Errorf("offset %d is outside the solid", offset)
	}

	return p.data[offset : offset+size], nil
}

// readLedge reads one convex piece.
func (p *phyParser) readLedge(ledge int64) error {
	b, err := p.at(ledge, ledgeSize)
	if err != nil {
		return err
	}
	points, count := ledge+int64(b.i32(0)), int64(int16(b.u16(12)))
	if count < 0 {
		return fmt.Errorf("piece has %d triangles", count)
	}
	if p.triangles += int(count); p.triangles > maxTriangles {
		return stderrors.New("physics mesh is too detailed")
	}
	if b, err = p.at(ledge+ledgeSize, count*ledgeTriangleSize); err != nil {
		return err
	}

	h := newHull()
	index := map[uint16]int{}
	for ; len(b) > 0; b = b[ledgeTriangleSize:] {
		var t [3]int
		for i := range t {
			// The start point is the low half of each edge.
			id := b.u16(4 + 4*i)
			at, ok := index[id]
			if !ok {
				raw, pointErr := p.at(points+int64(id)*ledgePointSize, ledgePointSize)
				if pointErr != nil {
					return pointErr
				}
				v := raw.vec(0).Scale(unitsPerMeter)
				// IVP has Y pointing down.
				v = bsp.Vec3{X: v.X, Y: v.Z, Z: -v.Y}
				if !v.Valid() {
					return stderrors.New("invalid point")
				}
				at = len(h.Points)
				index[id] = at
				h.Points = append(h.Points, v)
			}
			t[i] = at
		}
		h.Triangles = append(h.Triangles, t)
	}
	if len(h.Points) >= 4 {
		p.hulls = append(p.hulls, h)
	}

	return nil
}
