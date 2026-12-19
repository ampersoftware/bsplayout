package entities

import "github.com/ampersoftware/bsplayout/pkg/bsp"

func newObject(class, name, team string) Object {
	return Object{Class: class, Name: name, Team: team, Properties: map[string]any{}}
}

// Object is one gameplay entity.
type Object struct {
	Type, Class, Name string
	// Team is Red, Blue or Neutral.
	Team string
	Pos  bsp.Vec3
	// Volume is set for brush entities, whose Pos is its middle.
	Volume *Box
	// Properties holds what is specific to the type.
	Properties map[string]any
}

// text copies a key into the properties unless it is empty.
func (o *Object) text(e bsp.Entity, property, key string) {
	if v := e.Get(key); v != "" {
		o.Properties[property] = v
	}
}
