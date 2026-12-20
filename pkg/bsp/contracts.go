// Package bsp reads the parts of a map file that describe collision geometry
// and entities. It reads Source engine VBSP files, whose struct layouts follow
// public/bspfile.h and public/gamebspfile.h of the Source SDK 2013, and the
// version 30 files of GoldSrc (Half-Life, Counter-Strike 1.6), whose layouts
// follow common/bspfile.h of the Half-Life SDK. Input is treated as untrusted:
// every offset, length and index is checked before use.
package bsp

// The engines whose maps the package reads.
const (
	// Source maps are VBSP version 20, as Team Fortress 2 writes them.
	Source Engine = iota
	// GoldSrc maps are BSP version 30, from Half-Life and its mods. They have
	// no brushes: collision comes from the BSP tree of each model.
	GoldSrc
)

// Lump indexes from public/bspfile.h.
const (
	LumpEntities           = 0
	LumpPlanes             = 1
	LumpTexData            = 2
	LumpVertexes           = 3
	LumpNodes              = 5
	LumpTexInfo            = 6
	LumpFaces              = 7
	LumpLeafs              = 10
	LumpEdges              = 12
	LumpSurfEdges          = 13
	LumpModels             = 14
	LumpLeafBrushes        = 17
	LumpBrushes            = 18
	LumpBrushSides         = 19
	LumpDispInfo           = 26
	LumpDispVerts          = 33
	LumpGameLump           = 35
	LumpPakFile            = 40
	LumpTexDataStringData  = 43
	LumpTexDataStringTable = 44

	// LumpCount is HEADER_LUMPS from public/bspfile.h.
	LumpCount = 64
)

// Contents flags from public/bspflags.h.
const (
	ContentsSolid      = 0x1
	ContentsWindow     = 0x2
	ContentsGrate      = 0x8
	ContentsSlime      = 0x10
	ContentsWater      = 0x20
	ContentsMoveable   = 0x4000
	ContentsPlayerClip = 0x10000
	ContentsMonster    = 0x2000000

	// MaskPlayerSolid is MASK_PLAYERSOLID_BRUSHONLY: every brush that blocks a player.
	MaskPlayerSolid = ContentsSolid | ContentsMoveable | ContentsWindow | ContentsPlayerClip | ContentsGrate
	// MaskPlayerSolidProp is MASK_PLAYERSOLID, which applies to models.
	MaskPlayerSolidProp = MaskPlayerSolid | ContentsMonster
	// MaskWater is the swimmable contents.
	MaskWater = ContentsWater | ContentsSlime
)

// Surface flags from public/bspflags.h.
const (
	SurfSky2D = 0x2
	SurfSky   = 0x4
)

// Leaf contents of GoldSrc maps, CONTENTS_* from common/bspfile.h of the
// Half-Life SDK. Unlike the Source flags they are plain values.
const (
	GoldSrcContentsEmpty = -1
	GoldSrcContentsSolid = -2
	GoldSrcContentsWater = -3
	GoldSrcContentsSlime = -4
	GoldSrcContentsLava  = -5
	GoldSrcContentsSky   = -6
	// GoldSrcContentsCurrent0 to GoldSrcContentsCurrentDown are water that
	// pushes swimmers along.
	GoldSrcContentsCurrent0    = -9
	GoldSrcContentsCurrentDown = -14
)

// DispFlagNoHullCollision is SURF_NOHULL_COLL from public/bspflags.h: players
// pass through the displacement.
const DispFlagNoHullCollision = 0x4

// Engine is the engine a map was compiled for.
type Engine uint8

// File is a parsed map. The slices it returns are shared and must not be
// changed.
type File interface {
	// Engine returns the engine the map is for.
	Engine() Engine
	// Version returns the BSP version: 20 for Source and 30 for GoldSrc.
	Version() int
	// Revision returns the map revision the compiler stamped, 0 in GoldSrc.
	Revision() int
	// Lumps returns the lump directory. A GoldSrc map fills only the first
	// 15 entries, which mean what HEADER_LUMPS of its format says.
	Lumps() [LumpCount]LumpInfo
	// Entities returns the blocks of the entity lump, in file order.
	Entities() []Entity
	// Planes returns the planes. Brush planes face out of the brush.
	Planes() []Plane
	// Nodes returns the nodes of the BSP trees. In a GoldSrc map every node,
	// child and plane index they hold has been checked.
	Nodes() []Node
	// Leafs returns the leaves of the BSP trees.
	Leafs() []Leaf
	// LeafBrushes returns the brush indexes the leaves refer to.
	LeafBrushes() []uint16
	// Brushes returns the brushes.
	Brushes() []Brush
	// BrushSides returns the brush sides.
	BrushSides() []BrushSide
	// TexInfos returns the surface flags and materials of the brush sides.
	TexInfos() []TexInfo
	// Models returns the brush models. Model 0 is the world.
	Models() []Model
	// Displacements returns the displacements with their vertices in world space.
	Displacements() []Displacement
	// StaticProps returns the static props.
	StaticProps() []StaticProp
	// Pak returns the zip file with the custom content of the map.
	Pak() []byte
	// StaticPropError returns why the static props could not be read, or nil.
	// A layout without props is still useful, so that is not fatal.
	StaticPropError() error
	// PakError returns why the pak lump could not be read, or nil.
	PakError() error
	// ModelBrushes returns the sorted indexes of the brushes that belong to a
	// model, found by walking its BSP tree. The result is shared between calls.
	ModelBrushes(model int) ([]int, error)
}
