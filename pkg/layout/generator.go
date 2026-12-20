package layout

import (
	"math"
	"strings"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/entities"
	"github.com/ampersoftware/bsplayout/pkg/geom"
	"github.com/ampersoftware/bsplayout/pkg/models"
	"github.com/ampersoftware/bsplayout/pkg/render"
	"github.com/ampersoftware/bsplayout/pkg/surface"
	"github.com/ampersoftware/bsplayout/pkg/walk"
)

// volumeSteps is how many parts each side of a volume is cut into when looking
// for the floor below it.
const volumeSteps = 4

// warnedKinds is the order of the warnings per kind of object, fixed as map
// iteration is random.
var warnedKinds = []string{
	entities.Spawn, entities.ControlPoint, entities.CaptureArea, entities.CaptureZone, entities.Flag,
	entities.Resupply, entities.Health, entities.Ammo,
	entities.BombSite, entities.BuyZone, entities.Hostage, entities.RescueZone, entities.VIPZone, entities.EscapeZone,
	entities.Weapon, entities.Armor,
}

func newGenerator(name string, file bsp.File, library models.Library, cell float64, config Config) *generator {
	return &generator{name: name, file: file, library: library, cell: cell, config: config}
}

// generator carries the state of one Generate call.
type generator struct {
	name    string
	file    bsp.File
	library models.Library
	cell    float64
	config  Config

	objects []entities.Object
	player  walk.Player
	grid    walk.Grid
	floors  surface.Map
	doc     Document
}

// generate runs the pipeline.
func (g *generator) generate() (*Result, error) {
	g.objects = entities.Extract(g.file)
	g.player = walk.PlayerFor(g.file.Engine())
	if g.config.JumpHeight != 0 {
		g.player.Jump = g.config.JumpHeight
	}
	scene, stats, err := geom.Build(g.file, geom.Options{
		Ignore: g.config.IgnoreEntities, Include: g.config.SolidEntities, Models: g.library,
	})
	if err != nil {
		return nil, err
	}
	if err = scene.Index(g.player.HalfWidth); err != nil {
		return nil, err
	}
	g.grid = walk.NewGrid(scene, g.cell, g.player)
	if err = g.flood(); err != nil {
		return nil, err
	}
	g.floors, err = surface.Build(scene, g.grid, surface.Options{Unit: g.config.UnitsPerPixel, Margin: g.config.Margin})
	if err != nil {
		return nil, err
	}

	g.doc.SchemaVersion, g.doc.Map, g.doc.MapRevision = SchemaVersion, g.name, g.file.Revision()
	g.doc.Image = Image{File: "layout.png", Width: g.floors.Width(), Height: g.floors.Height()}
	g.doc.Transform = newTransform(g.floors)
	g.doc.World = g.bounds()
	g.addEntities()
	g.addTracks()
	g.warnGeometry(stats)

	return &Result{Image: render.Draw(g.floors), Document: g.doc, Scene: stats, Grid: g.grid, Floors: g.floors}, nil
}

// flood marks the playable area. Spawns go first, so that what only the other
// seeds reach can be told apart.
func (g *generator) flood() error {
	moves := g.player.Moves()
	spawns, others := entities.Seeds(g.objects)
	for _, s := range g.config.ExtraSeeds {
		others = append(others, bsp.Vec3{X: s[0], Y: s[1], Z: s[2]})
	}
	if len(spawns) == 0 {
		g.warn("no_spawns", 0, "the map has no player spawns, reachability starts from objectives and pickups only")
	}

	fromSpawns, err := g.grid.Flood(spawns, moves, walk.FromSpawn)
	if err != nil {
		return err
	}
	fromOthers, err := g.grid.Flood(others, moves, walk.FromSeed)
	if err != nil {
		return err
	}
	if fromSpawns+fromOthers == 0 {
		return ErrNoSeeds
	}

	return nil
}

// warn adds a warning to the document.
func (g *generator) warn(code string, count int, format string, args ...any) {
	g.doc.Warnings = append(g.doc.Warnings, newWarning(code, count, format, args...))
}

// bounds returns the edges of the image and the height range of its floors.
func (g *generator) bounds() Bounds {
	m := g.floors
	lo, hi := math.Inf(1), math.Inf(-1)
	for y := range m.Height() {
		for x := range m.Width() {
			for _, l := range m.Levels(x, y) {
				lo, hi = min(lo, float64(l.Z)), max(hi, float64(l.Z))
			}
		}
	}
	w, h := float64(m.Width())*m.Unit(), float64(m.Height())*m.Unit()

	return Bounds{
		Min: newPoint(bsp.Vec3{X: m.MinX(), Y: m.MaxY() - h, Z: lo}),
		Max: newPoint(bsp.Vec3{X: m.MinX() + w, Y: m.MaxY(), Z: hi}),
	}
}

// addEntities converts the objects and warns about those off the floor.
func (g *generator) addEntities() {
	g.doc.Entities = []Entity{}
	lost, isolated := map[string]int{}, map[string]int{}
	for _, o := range g.objects {
		e := g.entity(o)
		g.doc.Entities = append(g.doc.Entities, e)

		switch {
		case e.Reach == ReachNone && o.Type == entities.ControlPoint:
			reason := "there is no walkable floor within reach of it"
			if g.grid.LethalAt(o.Pos) {
				reason = "whoever falls from it lands in a lethal trigger_hurt"
			}
			g.warn("control_point_unreachable", 0, "control point %q is not on reachable floor: %s", o.Name, reason)
		case e.Reach == ReachNone:
			lost[o.Type]++
		case e.Reach == ReachSeed:
			isolated[o.Type]++
		}
	}

	for _, kind := range warnedKinds {
		if n := lost[kind]; n > 0 {
			g.warn(kind+"_unreachable", n, "%d %s entities are not on reachable floor", n, kind)
		}
		if n := isolated[kind]; n > 0 {
			g.warn(kind+"_isolated", n,
				"%d %s entities stand on floor that cannot be walked to from a spawn, usually because the way leads over a prop, lift or teleporter", n, kind)
		}
	}
}

// entity converts one object.
func (g *generator) entity(o entities.Object) Entity {
	t := g.doc.Transform
	e := Entity{
		Type: o.Type, Class: o.Class, Name: o.Name, Team: o.Team, Properties: o.Properties,
		World: newPoint(o.Pos), Pixel: t.Apply(o.Pos), Reach: ReachNone,
	}
	if v := o.Volume; v != nil {
		e.WorldBounds = &Bounds{Min: newPoint(v.Mins), Max: newPoint(v.Maxs)}
		e.PixelBounds = &PixelBounds{
			Min: t.Apply(bsp.Vec3{X: v.Mins.X, Y: v.Maxs.Y}),
			Max: t.Apply(bsp.Vec3{X: v.Maxs.X, Y: v.Mins.Y}),
		}
	}
	if z, state := g.floorBelow(o); state != walk.Unreached {
		z = coordinate(z).rounded()
		e.Floor, e.Reach = &z, ReachSpawn
		if state == walk.FromSeed {
			e.Reach = ReachSeed
		}
	}

	return e
}

// floorBelow finds the reachable floor an object belongs to.
func (g *generator) floorBelow(o entities.Object) (float64, walk.State) {
	if f := g.grid.ReachedNear(o.Pos); f != nil {
		return float64(f.Z), f.State
	}
	if o.Volume == nil {
		return 0, walk.Unreached
	}

	// The middle of a large volume can be off the floor while the rest is not.
	size := o.Volume.Maxs.Sub(o.Volume.Mins)
	for i := range volumeSteps + 1 {
		for j := range volumeSteps + 1 {
			p := o.Volume.Mins.Add(bsp.Vec3{X: size.X * float64(i) / volumeSteps, Y: size.Y * float64(j) / volumeSteps, Z: size.Z / 2})
			if f := g.grid.ReachedNear(p); f != nil {
				return float64(f.Z), f.State
			}
		}
	}

	return 0, walk.Unreached
}

// addTracks converts the path_track chains.
func (g *generator) addTracks() {
	g.doc.Tracks = []Track{}
	for _, t := range entities.Tracks(g.file) {
		out := Track{Payload: t.Payload, Team: t.Team}
		for _, p := range t.Points {
			out.Points = append(out.Points, TrackPoint{
				Name: p.Name, World: newPoint(p.Pos), Pixel: g.doc.Transform.Apply(p.Pos), ControlPoint: p.ControlPoint,
			})
		}
		g.doc.Tracks = append(g.doc.Tracks, out)
	}
}

// warnGeometry reports collision the layout does not know about.
func (g *generator) warnGeometry(stats geom.Stats) {
	if n := len(stats.Props.Missing); n > 0 {
		inside := 0
		for _, origin := range stats.Props.Missing {
			if g.grid.ReachedNear(origin) != nil {
				inside++
			}
		}
		g.warn("prop_models_missing", n,
			"%d solid props are ignored as their models were not found, %d of them in the playable area: the layout may lack crates, bridges or stairs. Models that are not packed into the map need the game directory",
			n, inside)
	}
	if n := len(stats.Props.Damaged); n > 0 {
		g.warn("prop_models_unreadable", n, "the collision of %d models could not be read: %s", n, strings.Join(stats.Props.Damaged, ", "))
	}
	if n := stats.Props.Moving; n > 0 {
		g.warn("dynamic_prop_collision", n, "%d solid prop_dynamic entities are ignored because they are scaled or the map moves, animates or toggles them", n)
	}
	if err := g.file.StaticPropError(); err != nil {
		g.warn("static_props_unreadable", 0, "static props could not be read: %v", err)
	}
	if err := g.file.PakError(); err != nil {
		g.warn("pak_unreadable", 0, "the files packed into the map could not be read: %v", err)
	}
	if stats.Hull0Only {
		g.warn("player_clips_missing", 0,
			"GoldSrc keeps player clips only in the collision of the bigger hulls, which is not read: areas that clips close off may show as playable")
	}
	if n := stats.DroppedCells; n > 0 {
		g.warn("degenerate_leaves", n, "%d solid leaves of the BSP trees enclosed nothing and were left out", n)
	}
	if n := len(stats.Skipped); n > 0 {
		g.warn("toggled_brushes", n, "treated as open because the map moves or toggles them: %s", strings.Join(stats.Skipped, ", "))
	}
	if g.doc.Warnings == nil {
		g.doc.Warnings = []Warning{}
	}
}
