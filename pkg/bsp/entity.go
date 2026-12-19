package bsp

import (
	"math"
	"strconv"
	"strings"
)

func newEntity(keys []KeyValue) Entity {
	return Entity{Keys: keys}
}

// Entity is one block of the entity lump. Keys may repeat (outputs do).
type Entity struct {
	Keys []KeyValue
}

// Get returns the first value of a key, matched case-insensitively as the
// engine does, or "".
func (e Entity) Get(key string) string {
	for _, kv := range e.Keys {
		if strings.EqualFold(kv.Key, key) {
			return kv.Value
		}
	}

	return ""
}

// ClassName returns the lower-cased classname.
func (e Entity) ClassName() string { return strings.ToLower(e.Get("classname")) }

// Name returns the targetname.
func (e Entity) Name() string { return e.Get("targetname") }

// Int returns a numeric key truncated to an int, or fallback.
func (e Entity) Int(key string, fallback int) int {
	f := e.Float(key, float64(fallback))
	if math.Abs(f) > math.MaxInt32 {
		return fallback
	}

	return int(f)
}

// Float returns a numeric key, or fallback.
func (e Entity) Float(key string, fallback float64) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(e.Get(key)), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return fallback
	}

	return f
}

// Vec returns an "x y z" key. ok is false when it is missing or malformed.
func (e Entity) Vec(key string) (v Vec3, ok bool) {
	parts := strings.Fields(e.Get(key))
	if len(parts) != 3 {
		return Vec3{}, false
	}
	for i, dst := range []*float64{&v.X, &v.Y, &v.Z} {
		f, err := strconv.ParseFloat(parts[i], 64)
		if err != nil {
			return Vec3{}, false
		}
		*dst = f
	}
	if !v.Valid() {
		return Vec3{}, false
	}

	return v, true
}

// ModelIndex returns the index of the entity's brush model ("*12"), or -1.
func (e Entity) ModelIndex() int {
	name, ok := strings.CutPrefix(e.Get("model"), "*")
	if !ok {
		return -1
	}
	i, err := strconv.Atoi(name)
	if err != nil || i < 0 {
		return -1
	}

	return i
}
