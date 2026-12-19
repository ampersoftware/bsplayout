// Package render draws the floors of a map from above.
package render

import "image/color"

// Palette and line weights. Widths are in pixels.
var (
	lowColor   = rgb{66, 76, 92}
	midColor   = rgb{134, 138, 140}
	highColor  = rgb{232, 222, 200}
	waterColor = rgb{58, 112, 150}

	wallColor   = color.NRGBA{22, 25, 31, 255}
	ledgeColor  = color.NRGBA{30, 34, 42, 205}
	borderColor = color.NRGBA{30, 34, 42, 120}
	stairColor  = color.NRGBA{30, 34, 42, 70}
	hiddenColor = color.NRGBA{24, 28, 36, 190}

	// overlayBackground is drawn under the layout on the debug overlay.
	overlayBackground = color.NRGBA{245, 245, 245, 255}
	// emptyCell is the colour of cells without a floor in the debug images.
	emptyCell = color.NRGBA{16, 16, 20, 255}
)

const (
	wallWidth, ledgeWidth, borderWidth, stairWidth, hiddenWidth = 3.0, 1.5, 1.5, 1.0, 1.6

	dashOn, dashOff = 6.0, 4.0
	// minDashed hides dashed specks shorter than this.
	minDashed = 12.0
	// lineTolerance is how far a smoothed line may leave the pixel borders.
	lineTolerance = 0.8
	// stairStep is the smallest height difference drawn as a line. A slope that
	// can be stood on rises no more than about one unit per unit.
	stairStep = 6.0
	// thinWall is the widest gap between two walls that is filled solid.
	thinWall = 40.0
	// shadowLength is the reach of the shadow below a ledge, in units.
	shadowLength = 40.0
	// minRange is the smallest height range shaded from dark to light, so that
	// a nearly flat map does not get full contrast.
	minRange = 256
)
