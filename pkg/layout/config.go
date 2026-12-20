package layout

import (
	"fmt"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// Config holds the settings a map may override. None are needed normally.
type Config struct {
	// UnitsPerPixel is the world size of an image pixel.
	UnitsPerPixel float64 `json:"units_per_pixel"`
	// Margin is the empty space around the layout, in world units.
	Margin float64 `json:"margin"`
	// JumpHeight is the highest ledge a player can get onto. 0 stands for the
	// crouch-jump of the map's game: 72 in TF2 and 63 in GoldSrc.
	JumpHeight float64 `json:"jump_height"`
	// IgnoreEntities and SolidEntities force brush entities to let players
	// through or to block them, by targetname or classname.
	IgnoreEntities []string `json:"ignore_entities"`
	SolidEntities  []string `json:"solid_entities"`
	// ExtraSeeds are world positions that count as reachable.
	ExtraSeeds [][3]float64 `json:"extra_seeds"`
}

// Validate checks the ranges.
func (c Config) Validate() error {
	switch {
	case c.UnitsPerPixel < 1 || c.UnitsPerPixel > 64:
		return fmt.Errorf("%w: units_per_pixel must be between 1 and 64", ErrInvalidConfig)
	case c.Margin < 0 || c.Margin > 4096:
		return fmt.Errorf("%w: margin must be between 0 and 4096", ErrInvalidConfig)
	case c.JumpHeight != 0 && (c.JumpHeight < 18 || c.JumpHeight > 1024):
		return fmt.Errorf("%w: jump_height must be 0 or between 18 and 1024", ErrInvalidConfig)
	}
	for _, s := range c.ExtraSeeds {
		if !(bsp.Vec3{X: s[0], Y: s[1], Z: s[2]}).Valid() {
			return fmt.Errorf("%w: extra seed %v is outside the world", ErrInvalidConfig, s)
		}
	}

	return nil
}
