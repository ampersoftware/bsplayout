package bsp

func newPlane(normal Vec3, dist float64) Plane {
	return Plane{Normal: normal, Dist: dist}
}

// Plane is a dplane_t. Brush planes face out of the brush.
type Plane struct {
	Normal Vec3
	Dist   float64
}
