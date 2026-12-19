package layout

import (
	"strings"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/entities"
	"github.com/ampersoftware/bsplayout/pkg/geom"
)

func TestGenerator_FloorBelowSearchesLargeVolumes(t *testing.T) {
	g := newGenerator("x", parse(t, arena(false)), nil, 8, DefaultConfig())
	if _, err := g.generate(); err != nil {
		t.Fatal(err)
	}
	// The middle is over the void beyond the wall, but a corner is in the room.
	o := entities.Object{Pos: bsp.Vec3{X: -400, Y: 600}, Volume: &entities.Box{
		Mins: bsp.Vec3{X: -500, Y: 100}, Maxs: bsp.Vec3{X: -300, Y: 1100, Z: 50},
	}}
	if z, state := g.floorBelow(o); state == 0 || z != 0 {
		t.Errorf("floorBelow() = %g, %d", z, state)
	}
	o.Volume = nil
	if _, state := g.floorBelow(o); state != 0 {
		t.Errorf("floorBelow() without a volume = %d", state)
	}
}

func TestGenerator_WarnGeometryNamesWhatIsLeftOut(t *testing.T) {
	g := newGenerator("x", parse(t, arena(false)), nil, 8, DefaultConfig())
	if _, err := g.generate(); err != nil {
		t.Fatal(err)
	}
	g.doc.Warnings = nil
	g.warnGeometry(geom.Stats{
		Skipped: []string{"func_wall gate"},
		Props:   geom.PropStats{Damaged: []string{"models/a.mdl: broken"}, Moving: 2},
	})
	var codes []string
	for _, w := range g.doc.Warnings {
		codes = append(codes, w.Code)
	}
	if got := strings.Join(codes, " "); got != "prop_models_unreadable dynamic_prop_collision toggled_brushes" {
		t.Errorf("warnings = %s", got)
	}
}

func TestGenerator_WarnsAboutAControlPointOverALethalTrigger(t *testing.T) {
	m := bsptest.Map{
		Entities: [][]string{
			{"classname", "worldspawn"},
			{"classname", "info_player_teamspawn", "origin", "0 0 1"},
			{"classname", "team_control_point", "origin", "600 0 0", "targetname", "pit"},
			{"classname", "trigger_hurt", "model", "*1", "damage", "1000"},
		},
		Boxes: []bsptest.Box{
			{Mins: v(-256, -256, -16), Maxs: v(256, 256, 0)},
			{Mins: v(-256, -256, -1016), Maxs: v(1024, 256, -1000)},
			{Mins: v(256, -256, -900), Maxs: v(1024, 256, -800), Model: 1},
		},
	}
	r, err := Generate("x", parse(t, m.Bytes()), nil, 8, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range r.Document.Warnings {
		if w.Code == "control_point_unreachable" && strings.Contains(w.Message, "trigger_hurt") {
			return
		}
	}
	t.Errorf("warnings = %v", r.Document.Warnings)
}
