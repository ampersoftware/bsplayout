package entities

import "github.com/ampersoftware/bsplayout/pkg/bsp"

// Extract returns the gameplay objects in the order of the entity lump.
func Extract(file bsp.File) []Object {
	return newExtractor(file).extractAll()
}

// Seeds returns the positions flood fill starts from: the spawns, and the
// objects that players must be able to get to some other way.
func Seeds(objects []Object) (spawns, others []bsp.Vec3) {
	for _, o := range objects {
		switch o.Type {
		case Spawn:
			spawns = append(spawns, o.Pos)
		case ControlPoint, Flag, Health, Ammo, BombSite, RescueZone, Hostage, Weapon, Armor:
			others = append(others, o.Pos)
		}
	}

	return spawns, others
}

// Tracks links the path_track entities of a map. Payload tracks come first.
func Tracks(file bsp.File) []Track {
	return newTrackLinker(file).link()
}
