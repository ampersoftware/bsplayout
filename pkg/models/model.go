package models

import "github.com/ampersoftware/bsplayout/pkg/bsp"

func newModel(contents int32, mins, maxs bsp.Vec3) Model {
	return Model{Contents: contents, Mins: mins, Maxs: maxs}
}

// Model is the collision of a studio model, in model space.
type Model struct {
	// Contents are the contents flags of the whole model.
	Contents int32
	// Mins and Maxs are the box used by props with bounding box collision.
	Mins, Maxs bsp.Vec3
	// Hulls are the convex pieces of the physics mesh. A model without one does
	// not collide.
	Hulls []Hull
}

// Solid reports whether the model blocks players.
func (m Model) Solid() bool { return m.Contents&bsp.MaskPlayerSolidProp != 0 }
