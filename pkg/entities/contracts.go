// Package entities picks the gameplay objects and payload tracks out of a
// map's entity lump.
package entities

// Types of Object.
const (
	Spawn        = "spawn"
	ControlPoint = "control_point"
	CaptureArea  = "capture_area"
	Health       = "health"
	Ammo         = "ammo"
	Resupply     = "resupply"
	Flag         = "flag"
	CaptureZone  = "capture_zone"
)

// Teams of Object and Track.
const (
	Red     = "red"
	Blue    = "blue"
	Neutral = "neutral"
)
