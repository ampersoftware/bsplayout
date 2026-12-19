package commands

import (
	"image/color"

	"github.com/ampersoftware/bsplayout/pkg/entities"
	"github.com/ampersoftware/bsplayout/pkg/layout"
	"github.com/ampersoftware/bsplayout/pkg/render"
)

// Marker colours of the debug overlay.
var (
	teamColors = map[string]color.NRGBA{"red": {200, 40, 40, 255}, "blue": {40, 90, 220, 255}, "neutral": {120, 120, 120, 255}}
	kindColors = map[string]color.NRGBA{entities.Health: {40, 180, 70, 255}, entities.Ammo: {240, 160, 20, 255}}

	payloadColor = color.NRGBA{150, 60, 200, 255}
	trackColor   = color.NRGBA{150, 150, 150, 255}
)

// Marker radii in pixels.
const pickupRadius, objectiveRadius = 4, 10

func newMarkerBuilder() *markerBuilder {
	return &markerBuilder{}
}

// markerBuilder turns a document into overlay markers.
type markerBuilder struct{}

// build places the markers only by the document's pixel positions, so that the
// overlay shows whether they agree with the image.
func (b *markerBuilder) build(d layout.Document) []render.Marker {
	var out []render.Marker
	for _, t := range d.Tracks {
		m := render.Marker{Color: payloadColor}
		if !t.Payload {
			m.Color = trackColor
		}
		for _, p := range t.Points {
			m.Line = append(m.Line, [2]float64{p.Pixel.X, p.Pixel.Y})
		}
		out = append(out, m)
	}
	for _, e := range d.Entities {
		if r := e.PixelBounds; r != nil {
			out = append(out, render.Marker{Color: teamColors[e.Team], Line: [][2]float64{
				{r.Min.X, r.Min.Y}, {r.Max.X, r.Min.Y}, {r.Max.X, r.Max.Y}, {r.Min.X, r.Max.Y}, {r.Min.X, r.Min.Y},
			}})

			continue
		}
		m := render.Marker{X: e.Pixel.X, Y: e.Pixel.Y, Radius: pickupRadius, Color: teamColors[e.Team]}
		if c, ok := kindColors[e.Type]; ok {
			m.Color = c
		}
		if e.Type == entities.ControlPoint || e.Type == entities.Flag {
			m.Radius = objectiveRadius
		}
		out = append(out, m)
	}

	return out
}
