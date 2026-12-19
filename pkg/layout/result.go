package layout

import (
	"image"

	"github.com/ampersoftware/bsplayout/pkg/geom"
	"github.com/ampersoftware/bsplayout/pkg/surface"
	"github.com/ampersoftware/bsplayout/pkg/walk"
)

// Result is everything a run produces.
type Result struct {
	Image    image.Image
	Document Document
	Scene    geom.Stats
	Grid     walk.Grid
	// Floors holds every level of every pixel, for images per floor.
	Floors surface.Map
}
