package render

import "image/color"

// rgb is a colour with float channels from 0 to 255.
type rgb [3]float64

// mix moves the colour towards another by t.
func (a rgb) mix(b rgb, t float64) rgb {
	for i := range a {
		a[i] += (b[i] - a[i]) * t
	}

	return a
}

// lit returns the colour scaled by light, opaque.
func (a rgb) lit(light float64) color.NRGBA {
	return color.NRGBA{channel(a[0] * light).byte(), channel(a[1] * light).byte(), channel(a[2] * light).byte(), 255}
}
