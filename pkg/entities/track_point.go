package entities

import "github.com/ampersoftware/bsplayout/pkg/bsp"

func newTrackPoint(name string, pos bsp.Vec3) TrackPoint {
	return TrackPoint{Name: name, Pos: pos}
}

// TrackPoint is one path_track.
type TrackPoint struct {
	Name string
	Pos  bsp.Vec3
	// ControlPoint is the point captured when the cart arrives here.
	ControlPoint string
}
