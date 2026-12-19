package geom

import (
	"fmt"
	"math"
	"slices"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/models"
)

const (
	// tileSize is the width of a lookup tile in units.
	tileSize = 128
	// maxWorld is MAX_COORD_INTEGER from public/worldsize.h. Nothing can exist
	// further out, so larger solids are cut there.
	maxWorld = 16384
	// maxTileEntries caps the lookup table. Real maps stay below a million.
	maxTileEntries = 64 << 20
	// touching is how close a derived hull plane must come to the point it is
	// derived at.
	touching = 0.01
)

var _ Scene = (*scene)(nil)

func newScene() *scene {
	inf := math.Inf(1)

	return &scene{mins: bsp.Vec3{X: inf, Y: inf, Z: inf}, maxs: bsp.Vec3{X: -inf, Y: -inf, Z: -inf}}
}

// scene holds solids and a tiled lookup table of them.
type scene struct {
	brushes   []brush
	triangles []triangle

	reach          float64
	minX, minY     float64
	width, height  int
	brushTiles     [][]int32
	triangleTiles  [][]int32
	mins, maxs     bsp.Vec3
	tileEntryCount int
}

func (s *scene) AddBrush(planes []bsp.Plane, origin, angles bsp.Vec3, flags Flags) {
	limit := bsp.Vec3{X: maxWorld, Y: maxWorld, Z: maxWorld}
	b := newBrush(flags, limit.Scale(-1), limit)
	for _, p := range planes {
		n := p.Normal
		if angles != (bsp.Vec3{}) {
			n = n.Rotate(angles)
		}
		d := p.Dist + n.Dot(origin)
		b.planes = append(b.planes, newPlane(n, d))

		// Compiled brushes always have the six axial planes, so this gives
		// tight bounds without computing windings.
		const axial = 0.99999
		switch {
		case n.X > axial:
			b.maxs.X = min(b.maxs.X, d)
		case n.X < -axial:
			b.mins.X = max(b.mins.X, -d)
		case n.Y > axial:
			b.maxs.Y = min(b.maxs.Y, d)
		case n.Y < -axial:
			b.mins.Y = max(b.mins.Y, -d)
		case n.Z > axial:
			b.maxs.Z = min(b.maxs.Z, d)
		case n.Z < -axial:
			b.mins.Z = max(b.mins.Z, -d)
		}
	}
	s.add(b)
}

// AddHull derives the planes of a convex hull. Growing a solid by a player's
// box means moving its planes out. Where the box slides along an edge that is
// not enough: the grown solid also has faces spanned by that edge and an edge
// of the box. Compiled brushes come with planes for them, and here they are
// derived.
func (s *scene) AddHull(h models.Hull, origin, angles bsp.Vec3, flags Flags) int {
	if len(h.Points) == 0 {
		return 0
	}
	points := make([]bsp.Vec3, len(h.Points))
	inf := math.Inf(1)
	b := newBrush(flags, bsp.Vec3{X: inf, Y: inf, Z: inf}, bsp.Vec3{X: -inf, Y: -inf, Z: -inf})
	for i, p := range h.Points {
		p = p.Rotate(angles).Add(origin)
		points[i] = p
		b.mins, b.maxs = b.mins.Min(p), b.maxs.Max(p)
	}
	if max(-b.mins.X, -b.mins.Y, -b.mins.Z, b.maxs.X, b.maxs.Y, b.maxs.Z) > maxWorld {
		return 0
	}

	both := func(n, at bsp.Vec3) {
		s.support(&b, points, n, at)
		s.support(&b, points, n.Scale(-1), at)
	}
	for _, n := range []bsp.Vec3{{X: 1}, {Y: 1}, {Z: 1}} {
		s.support(&b, points, n, b.maxs)
		s.support(&b, points, n.Scale(-1), b.mins)
	}
	for _, t := range h.Triangles {
		v := [3]bsp.Vec3{points[t[0]], points[t[1]], points[t[2]]}
		both(v[1].Sub(v[0]).Cross(v[2].Sub(v[0])), v[0])
	}
	for _, t := range h.Triangles {
		for i := range t {
			// Every edge belongs to two triangles with opposite directions.
			from, to := t[i], t[(i+1)%3]
			if from > to {
				continue
			}
			edge := points[to].Sub(points[from])
			both(edge.Cross(bsp.Vec3{X: 1}), points[from])
			both(edge.Cross(bsp.Vec3{Y: 1}), points[from])
		}
	}
	s.add(b)

	return len(b.planes)
}

// support adds to b the plane with normal n that touches the points, provided
// that it does so at the given point. No such plane can cut anything off.
func (s *scene) support(b *brush, points []bsp.Vec3, n, at bsp.Vec3) {
	length := n.Len()
	if length < 1e-6 {
		return
	}
	n = n.Scale(1 / length)
	for _, p := range b.planes {
		if p.x*n.X+p.y*n.Y+p.z*n.Z > 1-1e-7 {
			return
		}
	}
	d := math.Inf(-1)
	for _, p := range points {
		d = max(d, n.Dot(p))
	}
	if d-n.Dot(at) < touching {
		b.planes = append(b.planes, newPlane(n, d))
	}
}

// add stores a brush unless it encloses nothing.
func (s *scene) add(b brush) {
	if !b.encloses() {
		return
	}

	// Test the planes that decide most columns first: the sides.
	slices.SortStableFunc(b.planes, func(a, c plane) int {
		switch {
		case math.Abs(a.z) < math.Abs(c.z):
			return -1
		case math.Abs(a.z) > math.Abs(c.z):
			return 1
		}

		return 0
	})
	s.brushes = append(s.brushes, b)
	if b.flags&(Water|Lethal) == 0 {
		s.grow(b.mins, b.maxs)
	}
}

func (s *scene) AddTriangle(a, b, c bsp.Vec3, flags Flags) {
	t, ok := newTriangle(a, b, c, flags)
	if ok && max(-t.mins.X, -t.mins.Y, t.maxs.X, t.maxs.Y) <= maxWorld {
		s.triangles = append(s.triangles, t)
		s.grow(t.mins, t.maxs)
	}
}

// grow widens the bounds to a box.
func (s *scene) grow(mins, maxs bsp.Vec3) {
	s.mins, s.maxs = s.mins.Min(mins), s.maxs.Max(maxs)
}

func (s *scene) Bounds() (mins, maxs bsp.Vec3) { return s.mins, s.maxs }

func (s *scene) Index(reach float64) error {
	if s.mins.X > s.maxs.X {
		return ErrEmpty
	}

	s.reach = reach
	s.minX, s.minY = s.mins.X-reach, s.mins.Y-reach
	s.width = int((s.maxs.X+reach-s.minX)/tileSize) + 1
	s.height = int((s.maxs.Y+reach-s.minY)/tileSize) + 1
	s.brushTiles = make([][]int32, s.width*s.height)
	s.triangleTiles = make([][]int32, s.width*s.height)
	s.tileEntryCount = 0

	for i := range s.brushes {
		if err := s.insert(s.brushTiles, i, s.brushes[i].mins, s.brushes[i].maxs); err != nil {
			return err
		}
	}
	for i := range s.triangles {
		if err := s.insert(s.triangleTiles, i, s.triangles[i].mins, s.triangles[i].maxs); err != nil {
			return err
		}
	}

	return nil
}

// insert puts a solid into every tile its box reaches.
func (s *scene) insert(tiles [][]int32, index int, mins, maxs bsp.Vec3) error {
	x0 := max(0, int(math.Floor((mins.X-s.reach-s.minX)/tileSize)))
	y0 := max(0, int(math.Floor((mins.Y-s.reach-s.minY)/tileSize)))
	x1 := min(s.width-1, int(math.Floor((maxs.X+s.reach-s.minX)/tileSize)))
	y1 := min(s.height-1, int(math.Floor((maxs.Y+s.reach-s.minY)/tileSize)))
	if x1 < x0 || y1 < y0 {
		return nil
	}
	if s.tileEntryCount += (x1 - x0 + 1) * (y1 - y0 + 1); s.tileEntryCount > maxTileEntries {
		return fmt.Errorf("%w: more than %d tile entries", ErrTooDetailed, maxTileEntries)
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			tiles[y*s.width+x] = append(tiles[y*s.width+x], int32(index))
		}
	}

	return nil
}

func (s *scene) Density(x, y, size float64) int {
	n := 0
	for ty := math.Floor((y - s.minY) / tileSize); ty <= math.Floor((y+size-s.minY)/tileSize); ty++ {
		for tx := math.Floor((x - s.minX) / tileSize); tx <= math.Floor((x+size-s.minX)/tileSize); tx++ {
			if tx >= 0 && ty >= 0 && int(tx) < s.width && int(ty) < s.height {
				i := int(ty)*s.width + int(tx)
				n = max(n, len(s.brushTiles[i])+len(s.triangleTiles[i]))
			}
		}
	}

	return n
}

func (s *scene) Column(buf []Span, x, y, half float64) []Span {
	tx, ty := int(math.Floor((x-s.minX)/tileSize)), int(math.Floor((y-s.minY)/tileSize))
	if tx < 0 || ty < 0 || tx >= s.width || ty >= s.height {
		return buf
	}

	for _, i := range s.brushTiles[ty*s.width+tx] {
		b := &s.brushes[i]
		// Volumes that do not block act on the middle of the player.
		h := half
		if b.flags&(Water|Lethal) != 0 {
			h = 0
		}
		if lo, hi, nz, ok := b.column(x, y, h); ok {
			buf = append(buf, newSpan(lo, hi, nz, b.flags))
		}
	}
	for _, i := range s.triangleTiles[ty*s.width+tx] {
		t := &s.triangles[i]
		if lo, hi, ok := t.column(x, y, half); ok {
			buf = append(buf, newSpan(lo, hi, t.nz, t.flags))
		}
	}

	return buf
}
