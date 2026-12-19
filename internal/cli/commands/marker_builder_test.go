package commands

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/entities"
	"github.com/ampersoftware/bsplayout/pkg/layout"
)

func TestMarkerBuilder_PlacesMarkersByPixel(t *testing.T) {
	d := layout.Document{
		Tracks: []layout.Track{
			{Payload: true, Points: []layout.TrackPoint{{Pixel: layout.Pixel{X: 1, Y: 2}}, {Pixel: layout.Pixel{X: 3, Y: 4}}}},
			{Points: []layout.TrackPoint{{}}},
		},
		Entities: []layout.Entity{
			{Type: entities.Health, Team: "neutral", Pixel: layout.Pixel{X: 5, Y: 6}},
			{Type: entities.ControlPoint, Team: "red"},
			{Type: entities.CaptureArea, Team: "blue", PixelBounds: &layout.PixelBounds{Max: layout.Pixel{X: 10, Y: 10}}},
		},
	}

	m := newMarkerBuilder().build(d)

	if len(m) != 5 {
		t.Fatalf("build() = %d markers", len(m))
	}
	if m[0].Color != payloadColor || len(m[0].Line) != 2 || m[0].Line[1] != [2]float64{3, 4} || m[1].Color != trackColor {
		t.Errorf("tracks = %+v, %+v", m[0], m[1])
	}
	if m[2].Color != kindColors[entities.Health] || m[2].X != 5 || m[2].Radius != pickupRadius {
		t.Errorf("health = %+v", m[2])
	}
	if m[3].Radius != objectiveRadius || m[3].Color != teamColors["red"] {
		t.Errorf("control point = %+v", m[3])
	}
	if len(m[4].Line) != 5 || m[4].Line[2] != [2]float64{10, 10} {
		t.Errorf("capture area = %+v", m[4])
	}
}
