package geom

func newSpan(lo, hi, nz float64, flags Flags) Span {
	return Span{Lo: lo, Hi: hi, NZ: nz, Flags: flags}
}

// Span is a blocked or filled height range in a column.
type Span struct {
	Lo, Hi float64
	// NZ is the Z of the normal on top: 1 is level, below 0.7 is too steep.
	NZ    float64
	Flags Flags
}
