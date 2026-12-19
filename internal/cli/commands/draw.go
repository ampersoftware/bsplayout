package commands

import (
	"bytes"
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ampersoftware/bsplayout/internal/console"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/layout"
	"github.com/ampersoftware/bsplayout/pkg/render"
)

// Cell size limits of --cell, in units.
const minCell, maxCell = 2, 32

var (
	// errNoOut is returned without --out.
	errNoOut = stderrors.New("the --out flag is required")
	// errCell is returned for a --cell out of range.
	errCell = fmt.Errorf("the --cell flag must be between %d and %d", minCell, maxCell)
)

// NewDrawCommand returns `bsplayout draw`, which writes layout.png and
// layout.json for a map.
func NewDrawCommand() console.Command {
	d := newDrawCommand()

	return console.NewCommand("draw", d.run).
		SetUsage("<map.bsp>").
		SetDescription("Draw the layout of a map into layout.png and layout.json.").
		SetArguments(console.ExactArgs(1)).
		StringFlag(&d.out, "out", "", "Directory for layout.png and layout.json.").
		StringFlag(&d.game, "game", "", "The game's tf directory, for the models of props (default: the one the map is in).").
		Float64Flag(&d.cell, "cell", 8, "Grid cell size in units, from 2 to 32.").
		StringFlag(&d.config, "config", "", "JSON file with overrides.").
		BoolFlag(&d.debug, "debug", false, "Print a summary and write an image of every stage.")
}

func newDrawCommand() *drawCommand {
	return &drawCommand{}
}

// drawCommand holds the flags of `bsplayout draw`.
type drawCommand struct {
	out, game, config string
	cell              float64
	debug             bool
}

// run draws the map named by the only argument.
func (d *drawCommand) run(c console.Command, args []string) error {
	config, err := d.validate()
	if err != nil {
		return err
	}

	start := time.Now()
	path := args[0]
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	file, err := bsp.Open(path)
	if err != nil {
		c.Components().Error(fmt.Sprintf("read map: %v", err))

		return console.ErrFailure
	}
	if d.debug {
		newMapSummary(name, file).write(c.Components())
	}

	var result *layout.Result
	err = c.Components().Task(c.Context(), "Drawing "+name, func(context.Context) error {
		var generateErr error
		result, generateErr = d.generate(path, name, file, config)

		return generateErr
	})
	if err == nil {
		err = d.write(c, result)
	}
	if err != nil {
		c.Components().Error(err.Error())

		return console.ErrFailure
	}

	for _, w := range result.Document.Warnings {
		count := "warning"
		if w.Count > 0 {
			count = strconv.Itoa(w.Count)
		}
		c.Components().Caution(w.Code, count)
		if d.debug {
			c.Components().Line("  " + w.Message)
		}
	}
	if d.debug {
		newResultSummary(result).write(c.Components())
		c.Components().Detail("Time", time.Since(start).Round(time.Millisecond).String())
	}

	return nil
}

// validate checks the flags and reads the config.
func (d *drawCommand) validate() (layout.Config, error) {
	switch {
	case d.out == "":
		return layout.Config{}, errNoOut
	case !(d.cell >= minCell && d.cell <= maxCell):
		return layout.Config{}, errCell
	case d.config == "":
		return layout.DefaultConfig(), nil
	}

	return layout.LoadConfig(d.config)
}

// generate runs the pipeline with the models of the map and its game.
func (d *drawCommand) generate(path, name string, file bsp.File, config layout.Config) (*layout.Result, error) {
	library, err := newModelOpener(path, d.game).open(file)
	if err != nil {
		return nil, err
	}
	defer library.Close()

	result, err := layout.Generate(name, file, library, d.cell, config)
	if err != nil {
		return nil, fmt.Errorf("generate layout of %s: %w", name, err)
	}

	return result, nil
}

// write saves the layout, and the debug images when asked to.
func (d *drawCommand) write(c console.Command, result *layout.Result) error {
	if err := os.MkdirAll(d.out, 0o755); err != nil {
		return err
	}
	images := []string{"layout.png"}
	if err := d.writePNG("layout.png", result.Image); err != nil {
		return err
	}
	doc, err := json.MarshalIndent(result.Document, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(d.out, "layout.json"), append(doc, '\n'), 0o644); err != nil {
		return err
	}

	if d.debug {
		// Show what the flood fill left out as well, unless the map is too big.
		_ = result.Grid.LoadAll()
		for _, debug := range []struct {
			name string
			img  image.Image
		}{
			{"debug_1_heights.png", render.DebugHeights(result.Grid)},
			{"debug_2_reach.png", render.DebugReach(result.Grid)},
			{"debug_3_entities.png", render.DebugOverlay(result.Image, newMarkerBuilder().build(result.Document))},
		} {
			if err = d.writePNG(debug.name, debug.img); err != nil {
				return err
			}
			images = append(images, debug.name)
		}
	}

	for _, n := range images {
		c.Components().Detail("Image", filepath.Join(d.out, n))
	}
	c.Components().Detail("Metadata", filepath.Join(d.out, "layout.json"))

	return nil
}

// writePNG encodes an image into the output directory.
func (d *drawCommand) writePNG(name string, img image.Image) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(d.out, name), buf.Bytes(), 0o644)
}
