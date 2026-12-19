package layout

// Bounds is a world volume. For the image, X and Y are exactly its edges and Z
// spans the drawn floors.
type Bounds struct {
	Min Point `json:"min"`
	Max Point `json:"max"`
}
