// Package cli assembles the bsplayout command line.
package cli

import (
	"github.com/ampersoftware/bsplayout/internal/cli/commands"
	"github.com/ampersoftware/bsplayout/internal/console"
)

// NewApplication returns the bsplayout root command with every subcommand.
func NewApplication(version string) console.Command {
	return console.NewRootCommand("bsplayout", version).
		SetDescription("Draw top-down layouts of Team Fortress 2 maps.").
		AddCommand(
			commands.NewDrawCommand(),
			commands.NewInspectCommand(),
		)
}
