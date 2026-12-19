package models

import (
	stderrors "errors"
	"fmt"
	"os"
	"path/filepath"
)

// gameArchives are the archives with models, relative to the directory of
// gameinfo.txt and in the order the game searches them.
var gameArchives = []string{"tf2_misc_dir.vpk", "../hl2/hl2_misc_dir.vpk"}

// Open returns a library of the files packed into a map and those of the game.
// pak may be empty, and gameDir, the directory of gameinfo.txt, may be "".
func Open(pakData []byte, gameDir string) (Library, error) {
	var sources []Source
	if len(pakData) > 0 {
		p, err := newPak(pakData)
		if err != nil {
			return nil, err
		}
		sources = append(sources, p)
	}
	if gameDir == "" {
		return newLibrary(sources), nil
	}

	for _, name := range gameArchives {
		v, err := newVPK(filepath.Join(gameDir, filepath.FromSlash(name)))
		if err != nil {
			return nil, stderrors.Join(fmt.Errorf("game directory: %w", err), newLibrary(sources).Close())
		}
		sources = append(sources, v)
	}
	root, err := os.OpenRoot(gameDir)
	if err != nil {
		return nil, stderrors.Join(fmt.Errorf("game directory: %w", err), newLibrary(sources).Close())
	}

	return newLibrary(append(sources, newLoose(root))), nil
}

// Empty returns a library without sources, in which no model exists.
func Empty() Library {
	return newLibrary(nil)
}
