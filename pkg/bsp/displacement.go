package bsp

// Displacement powers from public/bspfile.h: MIN_MAP_DISP_POWER and
// MAX_MAP_DISP_POWER.
const (
	dispPowerMin = 2
	dispPowerMax = 4
)

func newDisplacement(power int, contents int32, flags uint32) Displacement {
	return Displacement{Power: power, Contents: contents, Flags: flags}
}

// Displacement is a ddispinfo_t with its vertices resolved to world space.
type Displacement struct {
	Power    int
	Contents int32
	// Flags are the collision flags vbsp packs into minTess.
	Flags uint32
	// Verts holds (2^Power+1)^2 positions, row by row.
	Verts []Vec3
}

// Side returns the number of vertices along one edge.
func (d Displacement) Side() int { return 1<<d.Power + 1 }

// Triangles returns vertex indexes in the order CCoreDispInfo's
// GenerateCollisionSurface in public/builddisp.cpp builds them: the diagonal
// alternates per quad.
func (d Displacement) Triangles() [][3]int {
	side := d.Side()
	out := make([][3]int, 0, 2*(side-1)*(side-1))
	for v := range side - 1 {
		for u := range side - 1 {
			n := v*side + u
			if n%2 == 1 {
				out = append(out, [3]int{n, n + side, n + 1}, [3]int{n + 1, n + side, n + side + 1})
			} else {
				out = append(out, [3]int{n, n + side, n + side + 1}, [3]int{n, n + side + 1, n + 1})
			}
		}
	}

	return out
}
