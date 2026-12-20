package render

import (
	"image"
	"image/color"
	"math"

	"github.com/ampersoftware/bsplayout/pkg/walk"
)

func newDebugDrawer(grid walk.Grid) *debugDrawer {
	return &debugDrawer{grid: grid}
}

// debugDrawer draws the walk grid one pixel per cell.
type debugDrawer struct {
	grid walk.Grid
}

// heights draws the highest floor of every cell, reachable or not.
func (d *debugDrawer) heights() image.Image {
	lo, hi := math.Inf(1), math.Inf(-1)
	a := d.grid.Filled()
	for y := a.Y0; y <= a.Y1; y++ {
		for x := a.X0; x <= a.X1; x++ {
			for _, f := range d.grid.Floors(x, y) {
				lo, hi = min(lo, float64(f.Z)), max(hi, float64(f.Z))
			}
		}
	}

	return d.image(func(floors []walk.Floor) (color.NRGBA, bool) {
		if len(floors) == 0 {
			return color.NRGBA{}, false
		}
		v := uint8(40 + 215*(float64(floors[len(floors)-1].Z)-lo)/max(hi-lo, 1))

		return color.NRGBA{v, v, v, 255}, true
	})
}

// reach colours cells by how they were reached.
func (d *debugDrawer) reach() image.Image {
	return d.image(func(floors []walk.Floor) (color.NRGBA, bool) {
		levels, state, lethal := 0, walk.Unreached, false
		for i := range floors {
			f := &floors[i]
			lethal = lethal || f.Lethal(d.grid.Player())
			if f.Reached() {
				levels++
				state = max(state, f.State)
			}
		}
		boost := uint8(min(levels-1, 3) * 45)
		switch {
		case levels == 0 && lethal:
			return color.NRGBA{120, 20, 20, 255}, true
		case levels == 0:
			return color.NRGBA{}, false
		case state == walk.FromSpawn:
			return color.NRGBA{boost, 110 + boost, boost, 255}, true
		default:
			return color.NRGBA{235, 130 + boost/2, 20, 255}, true
		}
	})
}

// image maps each filled cell to a pixel, with world +Y up.
func (d *debugDrawer) image(at func(floors []walk.Floor) (color.NRGBA, bool)) image.Image {
	a := d.grid.Filled()
	if a.Empty() {
		return image.NewNRGBA(image.Rect(0, 0, 0, 0))
	}
	img := image.NewNRGBA(image.Rect(0, 0, a.X1-a.X0+1, a.Y1-a.Y0+1))
	for y := a.Y0; y <= a.Y1; y++ {
		for x := a.X0; x <= a.X1; x++ {
			c, ok := at(d.grid.Floors(x, y))
			if !ok {
				c = emptyCell
			}
			img.SetNRGBA(x-a.X0, a.Y1-y, c)
		}
	}

	return img
}
