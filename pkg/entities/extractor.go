package entities

import (
	"strings"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// pickupPrefixes are the classname prefixes of pickups, with their type.
var pickupPrefixes = []struct{ prefix, kind string }{
	{"item_healthkit_", Health}, {"item_ammopack_", Ammo},
}

// goldSrcPickupPrefixes are the classname prefixes of GoldSrc pickups. What
// follows the prefix is kept as the size, or the weapon or ammo's name.
var goldSrcPickupPrefixes = []struct{ prefix, kind string }{
	{"weapon_", Weapon}, {"ammo_", Ammo},
}

// counterStrikeClasses only exist in Counter-Strike maps. Those without any
// still tell themselves apart from Half-Life maps by having more than one
// info_player_start.
var counterStrikeClasses = map[string]bool{
	"func_buyzone": true, "func_bomb_target": true, "info_bomb_target": true, "hostage_entity": true,
	"func_hostage_rescue": true, "info_hostage_rescue": true, "func_vip_safetyzone": true, "info_vip_start": true,
	"func_escapezone": true, "armoury_entity": true, "info_map_parameters": true,
}

// Teams of the "team" key of a func_buyzone, from the Counter-Strike FGD.
const (
	buyZoneTerrorists        = 1
	buyZoneCounterTerrorists = 2
)

func newExtractor(file bsp.File) *extractor {
	return &extractor{file: file, teams: newTeamNames()}
}

// extractor turns entities into objects.
type extractor struct {
	file  bsp.File
	teams teamNames
	// counterStrike is set for a GoldSrc map of Counter-Strike, whose
	// deathmatch spawns are the Terrorists'.
	counterStrike bool
}

// extractAll returns the gameplay objects in the order of the entity lump.
func (x *extractor) extractAll() []Object {
	extract := x.extract
	if x.file.Engine() == bsp.GoldSrc {
		x.counterStrike = x.isCounterStrike()
		extract = x.extractGoldSrc
	}
	var out []Object
	for _, e := range x.file.Entities() {
		if o, ok := extract(e); ok {
			out = append(out, o)
		}
	}

	return out
}

// extract returns the object of one entity, or false when it is not one.
func (x *extractor) extract(e bsp.Entity) (Object, bool) {
	o := newObject(e.ClassName(), e.Name(), x.teams.name(e.Int("TeamNum", 0)))
	needVolume := false

	switch o.Class {
	case "info_player_teamspawn":
		// Spawns for the match summary stand on a stage outside the map.
		if e.Int("MatchSummary", 0) != 0 {
			return o, false
		}
		o.Type = Spawn
		if a, ok := e.Vec("angles"); ok {
			o.Properties["yaw"] = a.Y
		}
		o.text(e, "control_point", "controlpoint")
	case "team_control_point":
		o.Type = ControlPoint
		o.Team = x.teams.name(e.Int("point_default_owner", 0))
		o.Properties["index"] = e.Int("point_index", 0)
		o.Properties["group"] = e.Int("point_group", 0)
		o.text(e, "label", "point_printname")
	case "trigger_capture_area":
		o.Type, needVolume = CaptureArea, true
		o.Properties["capture_seconds"] = e.Float("area_time_to_cap", 0)
		o.Properties["red_can_capture"] = e.Int("team_cancap_2", 1) != 0
		o.Properties["blue_can_capture"] = e.Int("team_cancap_3", 1) != 0
		o.text(e, "control_point", "area_cap_point")
	case "func_regenerate":
		o.Type, needVolume = Resupply, true
	case "func_capturezone":
		o.Type, needVolume = CaptureZone, true
	case "item_teamflag":
		o.Type = Flag
		o.Properties["game_type"] = e.Int("GameType", 0)
	default:
		for _, p := range pickupPrefixes {
			if size, ok := strings.CutPrefix(o.Class, p.prefix); ok {
				o.Type = p.kind
				o.Properties["size"] = size
			}
		}
		if o.Type == "" {
			return o, false
		}
	}

	if e.Int("StartDisabled", 0) != 0 {
		o.Properties["starts_disabled"] = true
	}
	// Something attached to a train or door is only here at the start.
	o.text(e, "attached_to", "parentname")

	return x.place(o, e, needVolume)
}

// isCounterStrike reports whether a GoldSrc map is made for Counter-Strike.
func (x *extractor) isCounterStrike() bool {
	starts := 0
	for _, e := range x.file.Entities() {
		class := e.ClassName()
		if counterStrikeClasses[class] {
			return true
		}
		if class == "info_player_start" {
			starts++
		}
	}

	return starts > 1
}

// extractGoldSrc returns the object of one entity of a GoldSrc map.
func (x *extractor) extractGoldSrc(e bsp.Entity) (Object, bool) {
	o := newObject(e.ClassName(), e.Name(), Neutral)
	needVolume := false

	switch o.Class {
	case "info_player_start", "info_player_deathmatch", "info_vip_start":
		o.Type = Spawn
		switch {
		case !x.counterStrike:
		case o.Class == "info_player_deathmatch":
			o.Team = Terrorists
		default:
			o.Team = CounterTerrorists
		}
		if o.Class == "info_vip_start" {
			o.Properties["vip"] = true
		}
		if a, ok := e.Vec("angles"); ok {
			o.Properties["yaw"] = a.Y
		} else if e.Get("angle") != "" {
			o.Properties["yaw"] = e.Float("angle", 0)
		}
	case "func_bomb_target", "info_bomb_target":
		o.Type, needVolume = BombSite, o.Class == "func_bomb_target"
	case "func_buyzone":
		o.Type, needVolume = BuyZone, true
		switch e.Int("team", 0) {
		case buyZoneTerrorists:
			o.Team = Terrorists
		case buyZoneCounterTerrorists:
			o.Team = CounterTerrorists
		}
	case "hostage_entity":
		o.Type = Hostage
	case "func_hostage_rescue", "info_hostage_rescue":
		o.Type, needVolume = RescueZone, o.Class == "func_hostage_rescue"
	case "func_vip_safetyzone":
		o.Type, needVolume = VIPZone, true
	case "func_escapezone":
		o.Type, needVolume = EscapeZone, true
	case "armoury_entity":
		o.Type = Weapon
		o.Properties["item"] = e.Int("item", 0)
	case "item_healthkit", "func_healthcharger":
		o.Type, needVolume = Health, o.Class == "func_healthcharger"
	case "item_battery", "func_recharge":
		o.Type, needVolume = Armor, o.Class == "func_recharge"
	default:
		for _, p := range goldSrcPickupPrefixes {
			if name, ok := strings.CutPrefix(o.Class, p.prefix); ok {
				o.Type = p.kind
				o.Properties["name"] = name
			}
		}
		if o.Type == "" {
			return o, false
		}
	}

	return x.place(o, e, needVolume)
}

// place puts an object at its origin, or in the bounds of its brush model
// when it needs a volume.
func (x *extractor) place(o Object, e bsp.Entity, needVolume bool) (Object, bool) {
	origin, hasOrigin := e.Vec("origin")
	model := e.ModelIndex()
	models := x.file.Models()
	switch {
	case needVolume && model > 0 && model < len(models):
		m := models[model]
		o.Volume = newBox(m.Mins.Add(origin), m.Maxs.Add(origin))
		o.Pos = o.Volume.Center()
	case hasOrigin:
		o.Pos = origin
	default:
		return o, false
	}

	return o, true
}
