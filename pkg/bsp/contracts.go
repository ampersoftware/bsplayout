// Package bsp reads the parts of a Source engine VBSP file that describe
// collision geometry and entities. Struct layouts follow public/bspfile.h and
// public/gamebspfile.h of the Source SDK 2013. Input is treated as untrusted:
// every offset, length and index is checked before use.
package bsp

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

// DispFlagNoHullCollision is SURF_NOHULL_COLL from public/bspflags.h: players
// pass through the displacement.
const DispFlagNoHullCollision = 0x4

// File is a parsed map. The slices it returns are shared and must not be
// changed.
type File interface {
	// Version returns the BSP version, which is always 20.
	Version() int
	// Revision returns the map revision the compiler stamped.
	Revision() int
	// Lumps returns the lump directory.
	Lumps() [LumpCount]LumpInfo
	// Entities returns the blocks of the entity lump, in file order.
	Entities() []Entity
	// Planes returns the planes. Brush planes face out of the brush.
	Planes() []Plane
	// Nodes returns the nodes of the BSP trees.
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
