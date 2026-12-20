package walk

import (
	"fmt"
	"math"
	"slices"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/geom"
)

const (
	// chunkSize is the width in cells of the blocks the grid is filled in.
	chunkSize = 64
	maxCells  = 24 << 20
	maxFloors = 48 << 20
	// maxWork bounds the solids tested while filling the grid.
	maxWork = 2e10
	// touch is the gap below which two solids count as one.
	touch = 0.05
	// slack is DIST_EPSILON from public/coordsize.h. Without it, a player would
	// get stuck between walls exactly as far apart as they are wide.
	slack = 0.03125
)

// Seed search limits.
const (
	seedRadius    = 72.0
	seedAbove     = 40.0
	seedBelow     = 512.0
	seedHullSlack = 2.0
)

// neighbours are the cells a player moves to from a cell.
var neighbours = [4][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

var _ Grid = (*grid)(nil)

func newGrid(scene geom.Scene, cell float64, player Player) *grid {
	mins, maxs := scene.Bounds()
	g := &grid{cell: cell, half: player.HalfWidth - cell/2 - slack, player: player, duck: float32(player.DuckHeight), scene: scene}
	g.minX, g.minY = math.Floor(mins.X/cell)*cell, math.Floor(mins.Y/cell)*cell
	g.width, g.height = int(math.Ceil((maxs.X-g.minX)/cell)), int(math.Ceil((maxs.Y-g.minY)/cell))
	g.across = (g.width + chunkSize - 1) / chunkSize
	g.chunks = make([]*chunk, g.across*((g.height+chunkSize-1)/chunkSize))

	return g
}

// grid is a Grid filled lazily, a chunk at a time.
type grid struct {
	cell          float64
	minX, minY    float64
	width, height int
	half          float64
	player        Player
	// duck is the player's ducked height, in the precision of floors.
	duck float32

	scene         geom.Scene
	chunks        []*chunk
	across        int
	spans         []geom.Span
	cells, floors int
	work          float64
	err           error
}

func (g *grid) Cell() float64   { return g.cell }
func (g *grid) MinX() float64   { return g.minX }
func (g *grid) MinY() float64   { return g.minY }
func (g *grid) Width() int      { return g.width }
func (g *grid) Height() int     { return g.height }
func (g *grid) Half() float64   { return g.half }
func (g *grid) Player() Player  { return g.player }
func (g *grid) FloorCount() int { return g.floors }

func (g *grid) Center(x, y int) (wx, wy float64) {
	return g.minX + (float64(x)+0.5)*g.cell, g.minY + (float64(y)+0.5)*g.cell
}

func (g *grid) CellAt(wx, wy float64) (x, y int) {
	return int(math.Floor((wx - g.minX) / g.cell)), int(math.Floor((wy - g.minY) / g.cell))
}

func (g *grid) Floors(x, y int) []Floor {
	if x < 0 || y < 0 || x >= g.width || y >= g.height {
		return nil
	}
	c := g.chunks[y/chunkSize*g.across+x/chunkSize]
	if c == nil {
		return nil
	}
	i := y%chunkSize*chunkSize + x%chunkSize

	return c.floors[c.start[i]:c.start[i+1]]
}

// load samples the chunk that holds a cell if that has not happened yet. Going
// over a limit sets err and leaves the rest of the grid empty.
func (g *grid) load(x, y int) {
	if x < 0 || y < 0 || x >= g.width || y >= g.height || g.err != nil {
		return
	}
	slot := &g.chunks[y/chunkSize*g.across+x/chunkSize]
	if *slot != nil {
		return
	}

	x0, y0 := x/chunkSize*chunkSize, y/chunkSize*chunkSize
	cornerX, cornerY := g.Center(x0, y0)
	g.cells += chunkSize * chunkSize
	g.work += float64(g.scene.Density(cornerX, cornerY, chunkSize*g.cell)) * chunkSize * chunkSize
	if g.cells > maxCells || g.floors > maxFloors || g.work > maxWork {
		g.err = fmt.Errorf("%w for a cell size of %g, use a larger --cell", ErrTooLarge, g.cell)

		return
	}

	c := newChunk(chunkSize * chunkSize)
	for cy := y0; cy < y0+chunkSize; cy++ {
		for cx := x0; cx < x0+chunkSize; cx++ {
			wx, wy := g.Center(cx, cy)
			g.spans = g.scene.Column(g.spans[:0], wx, wy, g.half)
			before := len(c.floors)
			c.floors = g.appendFloors(c.floors, g.spans)
			g.work += float64(len(c.floors)-before) * float64(len(g.spans))
			c.start = append(c.start, uint32(len(c.floors)))
		}
	}
	c.floors = slices.Clip(c.floors)
	g.floors += len(c.floors)
	*slot = c
}

func (g *grid) LoadAll() error {
	for y := 0; y < g.height; y += chunkSize {
		for x := 0; x < g.width; x += chunkSize {
			g.load(x, y)
		}
	}

	return g.err
}

// appendFloors turns the spans of one column into floors, lowest first.
func (g *grid) appendFloors(out []Floor, spans []geom.Span) []Floor {
	slices.SortFunc(spans, func(a, b geom.Span) int {
		switch {
		case a.Lo < b.Lo:
			return -1
		case a.Lo > b.Lo:
			return 1
		}

		return 0
	})

	first := len(out)
	open := false
	var top, nz float64
	var sky bool
	for _, s := range spans {
		if s.Flags&(geom.Water|geom.Lethal) != 0 {
			continue
		}
		// The feet must stay a ducked body's height below whatever is overhead.
		if lo := s.Lo - g.player.DuckHeight; open && lo > top+touch {
			out = append(out, newFloor(top, lo, nz, sky))
			open = false
		}
		switch {
		case !open || s.Hi > top+touch:
			if !open {
				top, nz = s.Hi, s.NZ
			} else {
				top, nz = max(top, s.Hi), s.NZ
			}
			sky = s.Flags&geom.Sky != 0
			open = true
		case s.Hi > top-touch:
			// Surfaces that meet: the flattest one carries the player.
			nz = max(nz, s.NZ)
			sky = sky && s.Flags&geom.Sky != 0
		}
	}
	if open {
		out = append(out, newFloor(top, math.Inf(1), nz, sky))
	}

	for i := first; i < len(out); i++ {
		f := &out[i]
		f.WaterZ = float32(math.Inf(-1))
		for _, s := range spans {
			if float32(s.Hi) <= f.Z || float32(s.Lo) > f.Ceil+g.duck {
				continue
			}
			switch {
			case s.Flags&geom.Lethal != 0:
				f.deadly = min(f.deadly, float32(s.Lo))
			case s.Flags&geom.Water != 0 && float32(s.Lo) < f.Z+g.duck:
				f.WaterZ = max(f.WaterZ, float32(s.Hi))
			}
		}
	}

	return out
}

func (g *grid) Filled() Area {
	return g.area(func(x, y int) bool { return true })
}

func (g *grid) Reached() Area {
	return g.area(func(x, y int) bool {
		floors := g.Floors(x, y)
		for i := range floors {
			if floors[i].Reached() {
				return true
			}
		}

		return false
	})
}

// area returns the bounds of the filled cells that match.
func (g *grid) area(match func(x, y int) bool) Area {
	a := newArea(g.width, g.height, -1, -1)
	for i, c := range g.chunks {
		if c == nil {
			continue
		}
		x0, y0 := i%g.across*chunkSize, i/g.across*chunkSize
		for y := y0; y < min(g.height, y0+chunkSize); y++ {
			for x := x0; x < min(g.width, x0+chunkSize); x++ {
				if match(x, y) {
					a = newArea(min(a.X0, x), min(a.Y0, y), max(a.X1, x), max(a.Y1, y))
				}
			}
		}
	}

	return a
}

func (g *grid) Seed(p bsp.Vec3) (x, y, floor int, ok bool) {
	// Objects are often sunk into a prop, such as the base of a control point.
	// They must not seed whatever lies below it, which may be outside the map.
	return g.find(p, func(f *Floor) bool {
		return f.Standable() && f.survives(float32(p.Z), g.duck) && !f.covered(p.Z, g.player.DuckHeight)
	})
}

func (g *grid) ReachedNear(p bsp.Vec3) *Floor {
	x, y, n, ok := g.find(p, (*Floor).Reached)
	if !ok {
		return nil
	}

	return &g.Floors(x, y)[n]
}

func (g *grid) LethalAt(p bsp.Vec3) bool {
	x, y := g.CellAt(p.X, p.Y)
	g.load(x, y)
	floors := g.Floors(x, y)
	for i := len(floors) - 1; i >= 0; i-- {
		if float64(floors[i].Z) <= p.Z {
			return !floors[i].survives(float32(p.Z), g.duck)
		}
	}

	return false
}

// find returns the best floor for a position among those accept allows.
func (g *grid) find(p bsp.Vec3, accept func(f *Floor) bool) (x, y, floor int, ok bool) {
	cx, cy := g.CellAt(p.X, p.Y)
	r := int(math.Ceil(seedRadius / g.cell))
	best := math.Inf(1)
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			wx, wy := g.Center(cx+dx, cy+dy)
			dist := math.Hypot(wx-p.X, wy-p.Y)
			if dist > seedRadius {
				continue
			}
			g.load(cx+dx, cy+dy)
			floors := g.Floors(cx+dx, cy+dy)
			for i := range floors {
				f := &floors[i]
				drop := p.Z - float64(f.Z)
				if !accept(f) || drop > seedBelow || drop < -seedAbove {
					continue
				}
				// Horizontal distance matters more than a short drop. Floors
				// above the point are only used when nothing below fits.
				cost := dist + max(drop, 0)/4
				if drop < -seedHullSlack {
					cost += seedRadius - drop
				}
				// Floors behind something solid are the last resort.
				if f.covered(p.Z, g.player.DuckHeight) {
					cost += seedBelow
				}
				if cost < best {
					best, x, y, floor, ok = cost, cx+dx, cy+dy, i, true
				}
			}
		}
	}

	return x, y, floor, ok
}

func (g *grid) Flood(seeds []bsp.Vec3, moves Moves, state State) (int, error) {
	landed := 0
	var queue []cellRef
	for _, p := range seeds {
		x, y, n, ok := g.Seed(p)
		if !ok {
			continue
		}
		landed++
		f := &g.Floors(x, y)[n]
		if f.State < state {
			f.State = state
			f.budget = f.rise(f.Z, moves)
			queue = append(queue, newCellRef(int32(x), int32(y), int32(n)))
		}
	}

	// A floor is revisited when it is entered with a larger budget, so the
	// result is a fixed point that does not depend on visiting order.
	for head := 0; head < len(queue); head++ {
		c := queue[head]
		from := g.Floors(int(c.x), int(c.y))[c.floor]
		for _, d := range neighbours {
			nx, ny := c.x+d[0], c.y+d[1]
			g.load(int(nx), int(ny))
			floors := g.Floors(int(nx), int(ny))
			for i := range floors {
				to := &floors[i]
				if !from.leadsTo(to) || !to.survives(from.Z, g.duck) {
					continue
				}
				budget := to.rise(min(from.budget, from.Ceil), moves)
				if to.State >= state && budget <= to.budget {
					continue
				}
				to.State, to.budget = state, budget
				queue = append(queue, newCellRef(nx, ny, int32(i)))
			}
		}

		// Drop the consumed part now and then to bound memory.
		if head > 1<<20 && head > len(queue)/2 {
			queue = append(queue[:0], queue[head+1:]...)
			head = -1
		}
	}

	return landed, g.err
}
