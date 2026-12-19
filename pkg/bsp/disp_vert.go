package bsp

func newDispVert(dir Vec3, dist float64) dispVert {
	return dispVert{dir: dir, dist: dist}
}

// dispVert is a CDispVert: a direction and how far to move along it.
type dispVert struct {
	dir  Vec3
	dist float64
}
