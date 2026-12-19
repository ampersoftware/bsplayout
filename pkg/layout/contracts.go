// Package layout runs the whole pipeline: geometry, reachability, floors,
// drawing and the metadata document.
package layout

// SchemaVersion changes when layout.json changes incompatibly.
const SchemaVersion = 1

// Values of Reach.
const (
	// ReachSpawn can be walked to from a team spawn.
	ReachSpawn Reach = "spawn"
	// ReachSeed is on drawn floor that the spawns do not connect to, usually
	// because the way there leads over a prop, lift or teleporter.
	ReachSeed Reach = "isolated"
	// ReachNone has no drawn floor.
	ReachNone Reach = "none"
)

// Reach says how an entity can be walked to.
type Reach string
