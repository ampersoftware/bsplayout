package commands

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ampersoftware/bsplayout/internal/console"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// NewInspectCommand returns `bsplayout inspect`, which summarises what a map
// file holds without drawing it.
func NewInspectCommand() console.Command {
	return console.NewCommand("inspect", newInspectCommand().run).
		SetUsage("<map.bsp>").
		SetDescription("Summarise the lumps and entities of a map.").
		SetArguments(console.ExactArgs(1))
}

func newInspectCommand() *inspectCommand {
	return &inspectCommand{}
}

// inspectCommand is `bsplayout inspect`, which has no flags.
type inspectCommand struct{}

// run reads the map named by the only argument.
func (i *inspectCommand) run(c console.Command, args []string) error {
	path := args[0]
	file, err := bsp.Open(path)
	if err != nil {
		c.Components().Error(fmt.Sprintf("read map: %v", err))

		return console.ErrFailure
	}
	newMapSummary(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), file).write(c.Components())

	return nil
}
