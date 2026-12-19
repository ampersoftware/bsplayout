package bsp

import "math"

// maxCoord bounds every coordinate the reader accepts. It is far beyond the
// engine's own limit of 16384, and keeps arithmetic on positions finite.
const maxCoord = 1 << 17

// Vec3 is a point or direction in world units. Being a plain value, it is
// built as a literal.
type Vec3 struct{ X, Y, Z float64 }

// Valid reports whether every component is finite and inside sane map limits.
func (v Vec3) Valid() bool {
	return math.Abs(v.X) <= maxCoord && math.Abs(v.Y) <= maxCoord && math.Abs(v.Z) <= maxCoord
}

// Add returns v+o.
func (v Vec3) Add(o Vec3) Vec3 { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }

// Sub returns v-o.
func (v Vec3) Sub(o Vec3) Vec3 { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }

// Scale returns v*s.
func (v Vec3) Scale(s float64) Vec3 { return Vec3{v.X * s, v.Y * s, v.Z * s} }

// Dot returns the dot product.
func (v Vec3) Dot(o Vec3) float64 { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

// Cross returns the cross product.
func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{v.Y*o.Z - v.Z*o.Y, v.Z*o.X - v.X*o.Z, v.X*o.Y - v.Y*o.X}
}

// Len returns the length.
func (v Vec3) Len() float64 { return math.Sqrt(v.Dot(v)) }

// Min returns the smallest of each component.
func (v Vec3) Min(o Vec3) Vec3 { return Vec3{min(v.X, o.X), min(v.Y, o.Y), min(v.Z, o.Z)} }

// Max returns the largest of each component.
func (v Vec3) Max(o Vec3) Vec3 { return Vec3{max(v.X, o.X), max(v.Y, o.Y), max(v.Z, o.Z)} }

// Rotate applies a QAngle (pitch, yaw, roll in degrees) the way the engine's
// AngleMatrix in mathlib/mathlib_base.cpp does.
func (v Vec3) Rotate(angles Vec3) Vec3 {
	sp, cp := math.Sincos(angles.X * math.Pi / 180)
	sy, cy := math.Sincos(angles.Y * math.Pi / 180)
	sr, cr := math.Sincos(angles.Z * math.Pi / 180)

	return Vec3{
		cp*cy*v.X + (sp*sr*cy-cr*sy)*v.Y + (sp*cr*cy+sr*sy)*v.Z,
		cp*sy*v.X + (sp*sr*sy+cr*cy)*v.Y + (sp*cr*sy-sr*cy)*v.Z,
		-sp*v.X + sr*cp*v.Y + cr*cp*v.Z,
	}
}
