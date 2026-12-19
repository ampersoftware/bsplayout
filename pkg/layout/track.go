package layout

// Track is a chain of path_track entities in travel order.
type Track struct {
	Payload bool         `json:"payload"`
	Team    string       `json:"team"`
	Points  []TrackPoint `json:"points"`
}
