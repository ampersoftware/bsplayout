package layout

import (
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"os"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/models"
	"github.com/ampersoftware/bsplayout/pkg/walk"
)

// maxConfigSize caps the override file.
const maxConfigSize = 1 << 20

// DefaultConfig returns the settings used without an override file.
func DefaultConfig() Config {
	return Config{UnitsPerPixel: 4, Margin: 64, JumpHeight: walk.DefaultMoves().Jump}
}

// LoadConfig reads an override file on top of the defaults. Unknown keys are
// errors, so that a typo does not go unnoticed.
func LoadConfig(path string) (Config, error) {
	c := DefaultConfig()
	f, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer f.Close()

	d := json.NewDecoder(io.LimitReader(f, maxConfigSize))
	d.DisallowUnknownFields()
	if err = d.Decode(&c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	if _, err = d.Token(); !stderrors.Is(err, io.EOF) {
		return c, fmt.Errorf("%s: unexpected data after the JSON object", path)
	}
	if err = c.Validate(); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}

	return c, nil
}

// Generate builds the layout of a map. The same input gives the same result.
// library finds the models of props; without it, nil, they are left out.
func Generate(name string, file bsp.File, library models.Library, cell float64, config Config) (*Result, error) {
	return newGenerator(name, file, library, cell, config).generate()
}
