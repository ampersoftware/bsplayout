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

	// Types of GoldSrc maps. The Counter-Strike objectives are BombSite,
	// BuyZone, Hostage, RescueZone, VIPZone and EscapeZone.
	BombSite   = "bomb_site"
	BuyZone    = "buy_zone"
	Hostage    = "hostage"
	RescueZone = "rescue_zone"
	VIPZone    = "vip_zone"
	EscapeZone = "escape_zone"
	Weapon     = "weapon"
	Armor      = "armor"
)

// Teams of Object and Track.
const (
	Red     = "red"
	Blue    = "blue"
	Neutral = "neutral"

	// CounterTerrorists and Terrorists are the teams of Counter-Strike.
	CounterTerrorists = "ct"
	Terrorists        = "t"
)
