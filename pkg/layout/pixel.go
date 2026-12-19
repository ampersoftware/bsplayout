package layout

// Pixel is an image position. Whole numbers are pixel corners: the middle of
// the top left pixel is 0.5, 0.5.
type Pixel struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}
