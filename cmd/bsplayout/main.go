// Command bsplayout draws a top-down layout of a Team Fortress 2 map from its
// .bsp file, with metadata for placing icons on it.
package main

import (
	"context"
	"os"

	"github.com/ampersoftware/bsplayout/internal/cli"
)

// Version is set at build time.
var Version = ""

func main() {
	if err := cli.NewApplication(Version).Call(context.Background(), os.Args[1:]...); err != nil {
		os.Exit(1)
	}
}
