package geom

import (
	stderrors "errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/models"
)

const (
	// lethalDamage is the trigger_hurt damage that kills every class outright.
	// The Heavy has 300 health, 450 when overhealed (tf_playerclass_shared.cpp).
	lethalDamage = 450
	// funcBrushNeverSolid is BRUSHSOLID_NEVER from game/server/modelentities.h.
	funcBrushNeverSolid = 1
	// spawnStartOff is SF_WALL_START_OFF from game/server/bmodels.cpp: the
	// brush starts invisible and not solid.
	spawnStartOff = 1
	// maxSides caps the brush sides put in the scene. Entities may share a
	// model and brushes their sides, so a small file can describe any amount
	// of geometry.
	maxSides = 8 << 20
	// maxHullWork caps the corners tested while building the planes of all
	// props, counted as corners times faces. The most detailed real maps stay
	// far below it. It caps the plane pairs clipped for GoldSrc trees too.
	maxHullWork = 1 << 30
	// goldSrcLethalDamage is the health of a GoldSrc player, which a
	// trigger_hurt must take to kill outright: CBasePlayer::Spawn in
	// dlls/player.cpp of the Half-Life SDK.
	goldSrcLethalDamage = 100
	// goldSrcHurtStartOff is SF_TRIGGER_HURT_START_OFF from dlls/triggers.cpp
	// of the Half-Life SDK.
	goldSrcHurtStartOff = 2
)

// goldSrcTargetKeys are the keys of a multi_manager that are not the names of
// what it fires.
var goldSrcTargetKeys = map[string]bool{
	"classname": true, "targetname": true, "origin": true, "angles": true, "spawnflags": true, "wait": true,
}

// staticClasses are brush entities that stay where they are. Doors, platforms,
// trains, respawn room visualizers and triggers are left out on purpose: they
// open, move or only block one team.
var staticClasses = map[string]bool{
	"func_brush": true, "func_wall": true, "func_wall_toggle": true, "func_lod": true,
	"func_breakable": true, "func_breakable_surf": true, "func_reflective_glass": true,
	"func_conveyor": true, "func_detail": true,
}

// invisibleMaterials are tool textures that draw nothing but still block players.
var invisibleMaterials = map[string]bool{
	"tools/toolsclip": true, "tools/toolsplayerclip": true, "tools/toolsinvisible": true,
	"tools/toolsblockbullets": true, "tools/toolsskybox": true, "tools/toolsskybox2d": true,
	"tools/toolsinvisibleladder": true, "tools/toolsblock_los": true,
}

func newBuilder(file bsp.File, options Options, s *scene) *builder {
	return &builder{
		file: file, options: options, scene: s, toggled: make(map[string]bool), animated: make(map[string]bool),
		carver: newTreeCarver(file, s),
	}
}

// builder carries the state of one Build call.
type builder struct {
	file    bsp.File
	options Options
	scene   *scene
	stats   Stats
	// toggled holds the lower-cased names that map logic turns on and off, and
	// animated those of props it animates or makes passable.
	toggled, animated map[string]bool
	// sides counts towards maxSides.
	sides int
	// hullWork counts towards maxHullWork.
	hullWork int
	// carver adds the solids of GoldSrc maps, which have no brushes.
	carver *treeCarver
}

// build adds everything that blocks.
func (b *builder) build() error {
	if b.file.Engine() == bsp.GoldSrc {
		return b.buildGoldSrc()
	}
	if err := b.addWorld(); err != nil {
		return err
	}
	b.addDisplacements()
	b.findToggled()
	for _, e := range b.file.Entities() {
		if err := b.addEntity(e); err != nil {
			return err
		}
	}

	return b.addProps()
}

// buildGoldSrc adds the leaves of the world tree and the static brush entities.
// GoldSrc maps have no props with collision.
func (b *builder) buildGoldSrc() error {
	b.stats.Hull0Only = true
	if err := b.carver.carve(0, bsp.Vec3{}, maxHullWork, b.goldSrcFlags); err != nil {
		return err
	}
	b.stats.WorldBrushes = b.carver.cells
	b.findGoldSrcToggled()
	for _, e := range b.file.Entities() {
		if err := b.addEntity(e); err != nil {
			return err
		}
	}
	b.stats.TreeCells, b.stats.DroppedCells = b.carver.cells, b.carver.dropped

	return nil
}

// goldSrcFlags returns what the leaves of the world tree become.
func (b *builder) goldSrcFlags(contents int32) (Flags, bool) {
	switch {
	case contents == bsp.GoldSrcContentsSolid:
		return 0, true
	case contents == bsp.GoldSrcContentsSky:
		return Sky, true
	case contents == bsp.GoldSrcContentsLava:
		return Lethal, true
	case contents == bsp.GoldSrcContentsWater || contents == bsp.GoldSrcContentsSlime ||
		(contents <= bsp.GoldSrcContentsCurrent0 && contents >= bsp.GoldSrcContentsCurrentDown):
		b.stats.WaterBrushes++

		return Water, true
	}

	return 0, false
}

// findGoldSrcToggled records the names that entities fire. GoldSrc has no
// outputs: an entity fires its target and killtarget, and a multi_manager
// every name it has a key for.
func (b *builder) findGoldSrcToggled() {
	for _, e := range b.file.Entities() {
		for _, key := range []string{"target", "killtarget"} {
			if name := strings.ToLower(e.Get(key)); name != "" {
				b.toggled[name] = true
			}
		}
		if e.ClassName() != "multi_manager" {
			continue
		}
		for _, kv := range e.Keys {
			if key := strings.ToLower(kv.Key); !goldSrcTargetKeys[key] {
				// Keys that repeat a name end in #1, #2 and so on.
				name, _, _ := strings.Cut(key, "#")
				b.toggled[name] = true
			}
		}
	}
}

func (b *builder) addWorld() error {
	brushes, err := b.file.ModelBrushes(0)
	if err != nil {
		return err
	}
	all := b.file.Brushes()
	for _, i := range brushes {
		if err = b.count(i); err != nil {
			return err
		}
		contents := all[i].Contents
		switch {
		case contents&bsp.MaskPlayerSolid != 0:
			b.stats.WorldBrushes++
			flags := b.visibility(i) | b.sky(i)
			if flags&Invisible != 0 {
				b.stats.ClipBrushes++
			}
			b.scene.AddBrush(b.planes(i), bsp.Vec3{}, bsp.Vec3{}, flags)
		case contents&bsp.MaskWater != 0:
			b.stats.WaterBrushes++
			b.scene.AddBrush(b.planes(i), bsp.Vec3{}, bsp.Vec3{}, Water)
		}
	}

	return nil
}

// count checks a brush against the limit on sides.
func (b *builder) count(brush int) error {
	if b.sides += 1 + int(b.file.Brushes()[brush].NumSides); b.sides > maxSides {
		return fmt.Errorf("%w: more than %d brush sides", ErrTooDetailed, maxSides)
	}

	return nil
}

// brushSides returns the sides of a brush.
func (b *builder) brushSides(brush int) []bsp.BrushSide {
	br := b.file.Brushes()[brush]

	return b.file.BrushSides()[br.FirstSide : br.FirstSide+br.NumSides]
}

// planes returns the planes of a brush.
func (b *builder) planes(brush int) []bsp.Plane {
	sides := b.brushSides(brush)
	planes := b.file.Planes()
	out := make([]bsp.Plane, 0, len(sides))
	for _, s := range sides {
		out = append(out, planes[s.Plane])
	}

	return out
}

// texInfo returns the texinfo of a side, or false for bevels and sides without one.
func (b *builder) texInfo(s bsp.BrushSide) (bsp.TexInfo, bool) {
	infos := b.file.TexInfos()
	if s.Bevel || s.TexInfo < 0 || int(s.TexInfo) >= len(infos) {
		return bsp.TexInfo{}, false
	}

	return infos[s.TexInfo], true
}

// visibility returns Invisible when no side of the brush draws anything.
func (b *builder) visibility(brush int) Flags {
	if b.file.Brushes()[brush].Contents&(bsp.MaskPlayerSolid&^bsp.ContentsPlayerClip) == 0 {
		return Invisible
	}
	for _, s := range b.brushSides(brush) {
		t, ok := b.texInfo(s)
		if ok && !t.Sky() && !invisibleMaterials[t.Material] && t.Material != "tools/toolsnodraw" {
			return 0
		}
	}

	return Invisible
}

// sky returns Sky when the flattest upward side of the brush shows the sky.
func (b *builder) sky(brush int) Flags {
	best, flags := 0.0, Flags(0)
	planes := b.file.Planes()
	for _, s := range b.brushSides(brush) {
		t, ok := b.texInfo(s)
		if !ok {
			continue
		}
		if nz := planes[s.Plane].Normal.Z; nz > best {
			best, flags = nz, 0
			if t.Sky() {
				flags = Sky
			}
		}
	}

	return flags
}

func (b *builder) addDisplacements() {
	for _, d := range b.file.Displacements() {
		if d.Contents&bsp.MaskPlayerSolid == 0 || d.Flags&bsp.DispFlagNoHullCollision != 0 {
			continue
		}
		for _, t := range d.Triangles() {
			b.scene.AddTriangle(d.Verts[t[0]], d.Verts[t[1]], d.Verts[t[2]], 0)
			b.stats.Triangles++
		}
	}
}

// findToggled records the targets of outputs that switch an entity on or off.
// An output value is "target,input,parameter,delay,times", with commas or the
// 0x1b separator.
func (b *builder) findToggled() {
	for _, e := range b.file.Entities() {
		for _, kv := range e.Keys {
			parts := strings.FieldsFunc(kv.Value, func(r rune) bool { return r == ',' || r == 0x1b })
			if len(parts) < 2 {
				continue
			}
			switch strings.ToLower(parts[1]) {
			case "enable", "disable", "toggle", "kill", "break":
				b.toggled[strings.ToLower(parts[0])] = true
			case "setanimation", "setdefaultanimation", "enablecollision", "disablecollision", "turnon", "turnoff":
				b.animated[strings.ToLower(parts[0])] = true
			}
		}
	}
}

func (b *builder) addEntity(e bsp.Entity) error {
	model := e.ModelIndex()
	// Model 0 is the world itself.
	if model <= 0 {
		return nil
	}

	class := e.ClassName()
	lethal := class == "trigger_hurt" && e.Int("StartDisabled", 0) == 0 && e.Get("parentname") == "" &&
		e.Float("damage", 0) >= lethalDamage
	if b.file.Engine() == bsp.GoldSrc {
		lethal = class == "trigger_hurt" && e.Int("spawnflags", 0)&goldSrcHurtStartOff == 0 &&
			e.Float("dmg", 0) >= goldSrcLethalDamage
	}
	if !lethal && !b.static(e) {
		return nil
	}
	if b.file.Engine() == bsp.GoldSrc {
		return b.addGoldSrcEntity(e, model, lethal)
	}

	brushes, err := b.file.ModelBrushes(model)
	if err != nil {
		return fmt.Errorf("%s %q: %w", class, e.Name(), err)
	}
	origin, _ := e.Vec("origin")
	angles, _ := e.Vec("angles")
	if lethal {
		b.stats.LethalVolumes++
	} else {
		b.stats.BrushEntities++
	}
	for _, i := range brushes {
		if err = b.count(i); err != nil {
			return err
		}
		flags := Lethal
		if !lethal {
			if b.file.Brushes()[i].Contents&bsp.MaskPlayerSolid == 0 {
				continue
			}
			flags = b.visibility(i)
			b.stats.EntityBrushes++
		}
		b.scene.AddBrush(b.planes(i), origin, angles, flags)
	}

	return nil
}

// addGoldSrcEntity adds the solid leaves of a brush entity's tree. GoldSrc
// does not turn brush entities by their angles, which give directions of
// movement instead.
func (b *builder) addGoldSrcEntity(e bsp.Entity, model int, lethal bool) error {
	flags := Flags(0)
	if lethal {
		flags = Lethal
		b.stats.LethalVolumes++
	} else {
		b.stats.BrushEntities++
	}
	before := b.carver.cells
	origin, _ := e.Vec("origin")
	err := b.carver.carve(model, origin, maxHullWork, func(contents int32) (Flags, bool) {
		return flags, contents == bsp.GoldSrcContentsSolid
	})
	if err != nil {
		return fmt.Errorf("%s %q: %w", e.ClassName(), e.Name(), err)
	}
	if !lethal {
		b.stats.EntityBrushes += b.carver.cells - before
	}

	return nil
}

// static reports whether a brush entity always blocks players.
func (b *builder) static(e bsp.Entity) bool {
	class, name := e.ClassName(), strings.ToLower(e.Name())
	if b.listed(b.options.Ignore, class, name) {
		return false
	}
	if b.listed(b.options.Include, class, name) {
		return true
	}
	if !staticClasses[class] || e.Int("StartDisabled", 0) != 0 {
		return false
	}

	switch class {
	case "func_brush":
		if e.Int("Solidity", 0) == funcBrushNeverSolid {
			return false
		}
	case "func_wall_toggle":
		if e.Int("spawnflags", 0)&spawnStartOff != 0 {
			return false
		}
	}

	// A GoldSrc func_wall that is fired only changes its texture.
	fired := name != "" && b.toggled[name] && !(b.file.Engine() == bsp.GoldSrc && class == "func_wall")
	if e.Get("parentname") != "" || fired {
		b.stats.Skipped = append(b.stats.Skipped, class+" "+e.Name())

		return false
	}

	return true
}

// listed reports whether a list names the class or the entity.
func (b *builder) listed(list []string, class, name string) bool {
	for _, want := range list {
		want = strings.ToLower(want)
		if want == class || (want == name && name != "") {
			return true
		}
	}

	return false
}

// addProps puts in static props and the prop_dynamic entities that stay put.
func (b *builder) addProps() error {
	for _, p := range b.file.StaticProps() {
		placed, err := b.addProp(p.Model, int(p.Solid), p.Origin, p.Angles)
		if err != nil {
			return err
		}
		if placed {
			b.stats.Props.Static++
		}
	}

	for _, e := range b.file.Entities() {
		class, name := e.ClassName(), strings.ToLower(e.Name())
		solid := e.Int("solid", bsp.SolidVPhysics)
		if !strings.HasPrefix(class, "prop_dynamic") || solid == 0 || b.listed(b.options.Ignore, class, name) {
			continue
		}
		moves := e.Get("parentname") != "" || e.Int("StartDisabled", 0) != 0 || e.Float("modelscale", 1) != 1 ||
			(name != "" && (b.toggled[name] || b.animated[name]))
		if moves && !b.listed(b.options.Include, class, name) {
			b.stats.Props.Moving++

			continue
		}
		origin, _ := e.Vec("origin")
		angles, _ := e.Vec("angles")
		placed, err := b.addProp(e.Get("model"), solid, origin, angles)
		if err != nil {
			return err
		}
		if placed {
			b.stats.Props.Dynamic++
		}
	}

	return nil
}

// addProp reports whether the prop has collision that blocks players.
func (b *builder) addProp(name string, solid int, origin, angles bsp.Vec3) (bool, error) {
	// The other solid types have no meaning for a model.
	if solid != bsp.SolidBBox && solid != bsp.SolidVPhysics {
		return false, nil
	}
	if b.options.Models == nil {
		b.stats.Props.Missing = append(b.stats.Props.Missing, origin)

		return false, nil
	}
	m, err := b.options.Models.Load(name)
	if stderrors.Is(err, fs.ErrNotExist) {
		b.stats.Props.Missing = append(b.stats.Props.Missing, origin)

		return false, nil
	}
	if err != nil {
		if text := err.Error(); !slices.Contains(b.stats.Props.Damaged, text) {
			b.stats.Props.Damaged = append(b.stats.Props.Damaged, text)
		}

		return false, nil
	}
	if !m.Solid() {
		return false, nil
	}

	hulls := m.Hulls
	if solid == bsp.SolidBBox {
		// The engine does not rotate bounding boxes.
		hulls, angles = []models.Hull{models.BoxHull(m.Mins, m.Maxs)}, bsp.Vec3{}
	}
	for _, h := range hulls {
		if b.hullWork += len(h.Points) * (1 + len(h.Triangles)); b.hullWork > maxHullWork {
			return false, fmt.Errorf("%w: the collision of the props is too detailed", ErrTooDetailed)
		}
		planes := b.scene.AddHull(h, origin, angles, 0)
		if b.sides += 1 + planes; b.sides > maxSides {
			return false, fmt.Errorf("%w: more than %d brush sides", ErrTooDetailed, maxSides)
		}
		b.stats.Props.Hulls++
	}

	return len(hulls) > 0, nil
}
