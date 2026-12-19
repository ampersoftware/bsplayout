package entities

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestExtractor_ReadsTheTypeSpecificProperties(t *testing.T) {
	objects := newExtractor(parse(t,
		[]string{"classname", "info_player_teamspawn", "origin", "0 0 1", "TeamNum", "2", "angles", "0 90 0", "controlpoint", "cp_a"},
		[]string{"classname", "team_control_point", "origin", "0 0 0", "targetname", "cp_a", "point_default_owner", "3",
			"point_index", "1", "point_group", "2", "point_printname", "#Mid"},
		[]string{"classname", "trigger_capture_area", "model", "*2", "origin", "10 10 0", "area_time_to_cap", "8",
			"team_cancap_3", "0", "area_cap_point", "cp_a"},
		[]string{"classname", "item_teamflag", "origin", "0 0 0", "GameType", "1", "StartDisabled", "1", "parentname", "cart"},
		[]string{"classname", "item_healthkit_small", "origin", "0 0 0"},
	)).extractAll()
	if len(objects) != 5 {
		t.Fatalf("%d objects", len(objects))
	}
	spawn, cp, area, flag, kit := objects[0], objects[1], objects[2], objects[3], objects[4]
	if spawn.Team != Red || spawn.Properties["yaw"] != 90.0 || spawn.Properties["control_point"] != "cp_a" {
		t.Errorf("spawn = %+v", spawn)
	}
	if cp.Team != Blue || cp.Properties["index"] != 1 || cp.Properties["group"] != 2 || cp.Properties["label"] != "#Mid" {
		t.Errorf("control point = %+v", cp)
	}
	if area.Properties["capture_seconds"] != 8.0 || area.Properties["red_can_capture"] != true || area.Properties["blue_can_capture"] != false {
		t.Errorf("capture area = %+v", area)
	}
	if flag.Properties["game_type"] != 1 || flag.Properties["starts_disabled"] != true || flag.Properties["attached_to"] != "cart" {
		t.Errorf("flag = %+v", flag)
	}
	if kit.Type != Health || kit.Properties["size"] != "small" {
		t.Errorf("health kit = %+v", kit)
	}
}

func TestExtractor_GivesBrushEntitiesTheirVolume(t *testing.T) {
	objects := newExtractor(parse(t,
		[]string{"classname", "func_regenerate", "model", "*2", "origin", "10 20 0"},
		[]string{"classname", "func_capturezone", "model", "*1", "origin", "0 0 0"},
	)).extractAll()
	if len(objects) != 2 {
		t.Fatalf("%d objects", len(objects))
	}
	if v := objects[0].Volume; v == nil || v.Mins != (bsp.Vec3{X: 10, Y: 20}) || v.Maxs != (bsp.Vec3{X: 110, Y: 70, Z: 20}) {
		t.Errorf("volume = %+v", v)
	}
	if objects[0].Pos != (bsp.Vec3{X: 60, Y: 45, Z: 10}) || objects[0].Type != Resupply || objects[1].Type != CaptureZone {
		t.Errorf("objects = %+v", objects)
	}
}

func TestExtractor_SkipsWhatCannotBePlaced(t *testing.T) {
	objects := newExtractor(parse(t,
		[]string{"classname", "info_player_teamspawn", "origin", "0 0 0", "MatchSummary", "1"},
		[]string{"classname", "item_ammopack_small"},
		[]string{"classname", "func_regenerate", "model", "*9"},
		[]string{"classname", "light", "origin", "0 0 0"},
	)).extractAll()
	if len(objects) != 0 {
		t.Errorf("extractAll() = %+v, want nothing", objects)
	}
}

func TestExtractor_UsesTheOriginOfABrushEntityWithoutAModel(t *testing.T) {
	objects := newExtractor(parse(t, []string{"classname", "func_regenerate", "origin", "5 6 7"})).extractAll()
	if len(objects) != 1 || objects[0].Volume != nil || objects[0].Pos != (bsp.Vec3{X: 5, Y: 6, Z: 7}) {
		t.Errorf("extractAll() = %+v", objects)
	}
}
