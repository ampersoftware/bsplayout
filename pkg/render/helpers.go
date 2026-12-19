package render

import (
	"image"
	"image/draw"

	"github.com/ampersoftware/bsplayout/pkg/surface"
	"github.com/ampersoftware/bsplayout/pkg/walk"
)

// Draw renders the top floor of every pixel, with dashed outlines for the
// floors it covers.
func Draw(m surface.Map) *image.NRGBA {
	return newRenderer(m).draw()
}

// DebugHeights draws the highest floor of every filled cell, reachable or not,
// one pixel per cell. Roofs and the 3D skybox are expected to show up here.
func DebugHeights(g walk.Grid) image.Image {
	return newDebugDrawer(g).heights()
}

// DebugReach colours cells by how they were reached: green from a spawn, orange
// only from a seed, red where the floor is lethal. Brighter cells have more
// reachable levels.
func DebugReach(g walk.Grid) image.Image {
	return newDebugDrawer(g).reach()
}

// DebugOverlay draws markers over a copy of the layout on a plain background,
// to check that entity positions and image agree.
func DebugOverlay(layout image.Image, markers []Marker) image.Image {
	b := layout.Bounds()
	img := image.NewNRGBA(b)
	draw.Draw(img, b, image.NewUniform(overlayBackground), image.Point{}, draw.Src)
	draw.Draw(img, b, layout, b.Min, draw.Over)
	for _, m := range markers {
		m.stencil(b.Dx(), b.Dy()).paint(img, m.Color, false)
	}

	return img
}
