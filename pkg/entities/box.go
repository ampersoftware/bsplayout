package entities

import "github.com/ampersoftware/bsplayout/pkg/bsp"

func newBox(mins, maxs bsp.Vec3) *Box {
	return &Box{Mins: mins, Maxs: maxs}
}

// Box is an axis-aligned volume.
type Box struct{ Mins, Maxs bsp.Vec3 }

// Center returns the middle of the box.
func (b *Box) Center() bsp.Vec3 { return b.Mins.Add(b.Maxs).Scale(0.5) }
