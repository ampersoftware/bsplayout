package layout

import (
	stderrors "errors"
	"testing"
)

func TestConfig_ValidateChecksEveryRange(t *testing.T) {
	for name, change := range map[string]func(c *Config){
		"pixels too small": func(c *Config) { c.UnitsPerPixel = 0.5 },
		"pixels too large": func(c *Config) { c.UnitsPerPixel = 65 },
		"negative margin":  func(c *Config) { c.Margin = -1 },
		"huge margin":      func(c *Config) { c.Margin = 5000 },
		"low jump":         func(c *Config) { c.JumpHeight = 10 },
		"high jump":        func(c *Config) { c.JumpHeight = 2000 },
		"seed outside":     func(c *Config) { c.ExtraSeeds = [][3]float64{{0, 0, 1e9}} },
	} {
		c := DefaultConfig()
		change(&c)
		if err := c.Validate(); !stderrors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: Validate() = %v", name, err)
		}
	}
}
