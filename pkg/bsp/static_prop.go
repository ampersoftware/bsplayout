package bsp

// Solid types of StaticProp.Solid, SolidType_t from public/const.h.
const (
	SolidNone     = 0
	SolidBBox     = 2
	SolidVPhysics = 6
)

func newStaticProp(model string, origin, angles Vec3, solid uint8) StaticProp {
	return StaticProp{Model: model, Origin: origin, Angles: angles, Solid: solid}
}

// StaticProp is the part of StaticPropLump_t shared by every lump version.
type StaticProp struct {
	Model  string
	Origin Vec3
	Angles Vec3
	// Solid is the SolidType_t: SolidNone, SolidBBox or SolidVPhysics.
	Solid uint8
}
