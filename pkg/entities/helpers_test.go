package entities

import (
	"slices"
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestExtract_KeepsGameplayObjectsInLumpOrder(t *testing.T) {
	objects := Extract(parse(t,
		[]string{"classname", "item_ammopack_full", "origin", "1 2 3"},
		[]string{"classname", "prop_static", "origin", "0 0 0"},
		[]string{"classname", "info_player_teamspawn", "origin", "4 5 6", "TeamNum", "3"},
	))
	if len(objects) != 2 || objects[0].Type != Ammo || objects[1].Type != Spawn || objects[1].Team != Blue {
		t.Errorf("Extract() = %+v", objects)
	}
}

func TestSeeds_SplitsSpawnsFromTheOtherSeeds(t *testing.T) {
	spawns, others := Seeds([]Object{
		{Type: Spawn, Pos: bsp.Vec3{X: 1}}, {Type: ControlPoint, Pos: bsp.Vec3{X: 2}}, {Type: Resupply, Pos: bsp.Vec3{X: 3}},
		{Type: Flag, Pos: bsp.Vec3{X: 4}}, {Type: Health, Pos: bsp.Vec3{X: 5}}, {Type: Ammo, Pos: bsp.Vec3{X: 6}},
		{Type: CaptureArea, Pos: bsp.Vec3{X: 7}}, {Type: BombSite, Pos: bsp.Vec3{X: 8}}, {Type: BuyZone, Pos: bsp.Vec3{X: 9}},
		{Type: Hostage, Pos: bsp.Vec3{X: 10}},
	})
	if !slices.Equal(spawns, []bsp.Vec3{{X: 1}}) || !slices.Equal(others, []bsp.Vec3{{X: 2}, {X: 4}, {X: 5}, {X: 6}, {X: 8}, {X: 10}}) {
		t.Errorf("Seeds() = %v, %v", spawns, others)
	}
}

func TestTracks_PutsPayloadTracksFirst(t *testing.T) {
	tracks := Tracks(parse(t,
		[]string{"classname", "path_track", "targetname", "deco1", "target", "deco2", "origin", "0 0 0"},
		[]string{"classname", "path_track", "targetname", "deco2", "origin", "0 9 0"},
		[]string{"classname", "path_track", "targetname", "cart1", "target", "cart2", "origin", "1 0 0"},
		[]string{"classname", "path_track", "targetname", "cart2", "origin", "2 0 0"},
		[]string{"classname", "team_train_watcher", "start_node", "cart1", "TeamNum", "3"},
	))
	if len(tracks) != 2 || !tracks[0].Payload || tracks[0].Team != Blue || tracks[0].Points[0].Name != "cart1" {
		t.Errorf("Tracks() = %+v", tracks)
	}
	if tracks[1].Payload || tracks[1].Team != Neutral || tracks[1].Points[0].Name != "deco1" {
		t.Errorf("decoration track = %+v", tracks[1])
	}
}
