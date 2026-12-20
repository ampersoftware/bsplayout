// Package bsptest writes small VBSP and GoldSrc files, models and pak files for
// tests.
//
// It repeats the format constants on purpose instead of importing them from
// pkg/bsp, so that tests catch mistakes in the reader.
package bsptest

// Lump indexes from public/bspfile.h.
const (
	lumpEntities           = 0
	lumpPlanes             = 1
	lumpTexData            = 2
	lumpVertexes           = 3
	lumpTexInfo            = 6
	lumpFaces              = 7
	lumpLeafs              = 10
	lumpEdges              = 12
	lumpSurfEdges          = 13
	lumpModels             = 14
	lumpLeafBrushes        = 17
	lumpBrushes            = 18
	lumpBrushSides         = 19
	lumpDispInfo           = 26
	lumpDispVerts          = 33
	lumpGameLump           = 35
	lumpPakFile            = 40
	lumpTexDataStringData  = 43
	lumpTexDataStringTable = 44
)

// GoldSrc lump indexes and header from common/bspfile.h of the Half-Life SDK.
const (
	goldSrcVersion   = 30
	goldSrcLumpCount = 15
	goldSrcPlanes    = 1
	goldSrcNodes     = 5
	goldSrcLeafs     = 10
	goldSrcModels    = 14
)

// GoldSrc leaf contents from common/bspfile.h of the Half-Life SDK.
const (
	goldSrcEmpty = -1
	goldSrcSolid = -2
	goldSrcWater = -3
	goldSrcSky   = -6
)

// Contents and surface flags from public/bspflags.h.
const (
	Solid      = 0x1
	Water      = 0x20
	PlayerClip = 0x10000
	surfSky    = 0x4
)

// Solid types of Prop from public/const.h.
const (
	SolidNone     = 0
	SolidBBox     = 2
	SolidVPhysics = 6
)

// DefaultPropModel is the model of a Prop that names none.
const DefaultPropModel = "models/crate.mdl"

// Vec is a position.
type Vec = [3]float32
