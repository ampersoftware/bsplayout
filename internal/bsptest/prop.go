package bsptest

// Prop is a static prop.
type Prop struct {
	Origin, Angles Vec
	// Model defaults to DefaultPropModel.
	Model string
	// Solid is the solid type. It defaults to SolidVPhysics unless NotSolid
	// is set.
	Solid    uint8
	NotSolid bool
}

// model returns the model name with its default.
func (p Prop) model() string {
	if p.Model == "" {
		return DefaultPropModel
	}

	return p.Model
}

// solid returns the solid type with its default.
func (p Prop) solid() uint8 {
	switch {
	case p.NotSolid:
		return SolidNone
	case p.Solid == 0:
		return SolidVPhysics
	}

	return p.Solid
}
