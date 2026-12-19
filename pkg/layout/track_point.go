package layout

// TrackPoint is one path_track.
type TrackPoint struct {
	Name         string `json:"name,omitempty"`
	World        Point  `json:"world"`
	Pixel        Pixel  `json:"pixel"`
	ControlPoint string `json:"control_point,omitempty"`
}
