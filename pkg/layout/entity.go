package layout

// Entity is one gameplay object.
type Entity struct {
	Type  string `json:"type"`
	Class string `json:"class"`
	Name  string `json:"name,omitempty"`
	Team  string `json:"team"`
	World Point  `json:"world"`
	Pixel Pixel  `json:"pixel"`
	// Floor is the height of the ground below, when there is any.
	Floor       *float64       `json:"floor_z,omitempty"`
	Reach       Reach          `json:"reachable_from"`
	WorldBounds *Bounds        `json:"world_bounds,omitempty"`
	PixelBounds *PixelBounds   `json:"pixel_bounds,omitempty"`
	Properties  map[string]any `json:"properties"`
}
