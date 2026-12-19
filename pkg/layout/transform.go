package layout

import (
	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/surface"
)

// newTransform describes an image frame.
func newTransform(m surface.Map) Transform {
	u := m.Unit()

	return Transform{UnitsPerPixel: u, ScaleX: 1 / u, ScaleY: -1 / u, OffsetX: -m.MinX() / u, OffsetY: m.MaxY() / u}
}

// Transform maps world to image: pixel.x = world.x*scale_x + offset_x and
// pixel.y = world.y*scale_y + offset_y. scale_y is negative as +Y points up.
type Transform struct {
	UnitsPerPixel float64 `json:"units_per_pixel"`
	ScaleX        float64 `json:"scale_x"`
	ScaleY        float64 `json:"scale_y"`
	OffsetX       float64 `json:"offset_x"`
	OffsetY       float64 `json:"offset_y"`
}

// Apply converts a world position.
func (t Transform) Apply(p bsp.Vec3) Pixel {
	return Pixel{X: coordinate(p.X*t.ScaleX + t.OffsetX).rounded(), Y: coordinate(p.Y*t.ScaleY + t.OffsetY).rounded()}
}
