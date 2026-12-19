package render

// channel is a colour channel from 0 to 255.
type channel float64

// byte rounds the channel, clamped to its range.
func (v channel) byte() uint8 { return uint8(min(255, max(0, float64(v))) + 0.5) }
