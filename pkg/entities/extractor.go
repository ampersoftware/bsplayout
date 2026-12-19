package entities

import (
	"strings"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// pickupPrefixes are the classname prefixes of pickups, with their type.
var pickupPrefixes = []struct{ prefix, kind string }{
	{"item_healthkit_", Health}, {"item_ammopack_", Ammo},
}

func newExtractor(file bsp.File) *extractor {
	return &extractor{file: file, teams: newTeamNames()}
}

// extractor turns entities into objects.
type extractor struct {
	file  bsp.File
	teams teamNames
}

// extractAll returns the gameplay objects in the order of the entity lump.
func (x *extractor) extractAll() []Object {
	var out []Object
	for _, e := range x.file.Entities() {
		if o, ok := x.extract(e); ok {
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
