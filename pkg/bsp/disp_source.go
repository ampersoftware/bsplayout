package bsp

import "fmt"

// dispFlagsMarker is the bit vbsp sets in minTess when it holds flags rather
// than a tesselation count, from public/builddisp.h.
const dispFlagsMarker = 0x80000000

func newDispSource(verts []Vec3, edges [][2]uint16, surfEdges []int32, faces []dispFace, field []dispVert) *dispSource {
	return &dispSource{verts: verts, edges: edges, surfEdges: surfEdges, faces: faces, field: field}
}

// dispSource holds the lumps that displacements refer to.
type dispSource struct {
	verts     []Vec3
	edges     [][2]uint16
	surfEdges []int32
	faces     []dispFace
	field     []dispVert
}

// displacement decodes one ddispinfo_t.
func (s *dispSource) displacement(r record) (Displacement, error) {
	start, err := r.vec(0)
	if err != nil {
		return Displacement{}, err
	}
	first, power, faceIndex := r.i32(12), r.i32(20), int(r.u16(36))
	if power < dispPowerMin || power > dispPowerMax {
		return Displacement{}, fmt.Errorf("power %d is outside %d..%d", power, dispPowerMin, dispPowerMax)
	}
	side := int32(1)<<power + 1
	if !newIndexRange(first, side*side).within(len(s.field)) {
		return Displacement{}, fmt.Errorf("vertices %d+%d are out of range", first, side*side)
	}
	if faceIndex >= len(s.faces) {
		return Displacement{}, fmt.Errorf("face %d is out of range", faceIndex)
	}

	var flags uint32
	if tess := r.u32(24); tess&dispFlagsMarker != 0 {
		flags = tess &^ dispFlagsMarker
	}
	d := newDisplacement(int(power), r.i32(32), flags)

	corners, err := s.quad(s.faces[faceIndex])
	if err != nil {
		return d, err
	}
	d.Verts, err = s.displace(corners, start, int(side), s.field[first:first+side*side])

	return d, err
}

// quad returns the four corners of a base face in winding order.
func (s *dispSource) quad(f dispFace) (corners [4]Vec3, err error) {
	if f.numEdges != 4 {
		return corners, fmt.Errorf("base face has %d edges, expected 4", f.numEdges)
	}
	if !newIndexRange(f.firstEdge, 4).within(len(s.surfEdges)) {
		return corners, fmt.Errorf("surfedges at %d are out of range", f.firstEdge)
	}

	for i := range corners {
		// A negative surfedge means the edge is walked backwards.
		e, end := int64(s.surfEdges[int(f.firstEdge)+i]), 0
		if e < 0 {
			e, end = -e, 1
		}
		if e >= int64(len(s.edges)) {
			return corners, fmt.Errorf("edge %d is out of range", e)
		}
		v := int(s.edges[e][end])
		if v >= len(s.verts) {
			return corners, fmt.Errorf("vertex %d is out of range", v)
		}
		corners[i] = s.verts[v]
	}

	return corners, nil
}

// displace interpolates the base quad and moves each vertex along its field
// vector, as CCoreDispInfo::GenerateDispSurf in public/builddisp.cpp does.
func (s *dispSource) displace(corners [4]Vec3, start Vec3, side int, field []dispVert) ([]Vec3, error) {
	// The grid starts at the corner nearest to startPosition.
	first := 0
	for i := range corners {
		if corners[i].Sub(start).Len() < corners[first].Sub(start).Len() {
			first = i
		}
	}
	p0, p1, p2, p3 := corners[first], corners[(first+1)%4], corners[(first+2)%4], corners[(first+3)%4]

	step := 1 / float64(side-1)
	out := make([]Vec3, 0, side*side)
	for i := range side {
		left := p0.Add(p1.Sub(p0).Scale(float64(i) * step))
		right := p3.Add(p2.Sub(p3).Scale(float64(i) * step))
		for j := range side {
			f := field[i*side+j]
			v := left.Add(right.Sub(left).Scale(float64(j) * step)).Add(f.dir.Scale(f.dist))
			if !v.Valid() {
				return nil, fmt.Errorf("vertex %d is displaced to %v", i*side+j, v)
			}
			out = append(out, v)
		}
	}

	return out, nil
}
