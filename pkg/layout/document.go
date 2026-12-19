package layout

// Document is layout.json.
type Document struct {
	SchemaVersion int       `json:"schema_version"`
	Map           string    `json:"map"`
	MapRevision   int       `json:"map_revision"`
	Image         Image     `json:"image"`
	World         Bounds    `json:"world_bounds"`
	Transform     Transform `json:"transform"`
	Entities      []Entity  `json:"entities"`
	Tracks        []Track   `json:"tracks"`
	Warnings      []Warning `json:"warnings"`
}
