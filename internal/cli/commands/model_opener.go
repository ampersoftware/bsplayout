package commands

import (
	"os"
	"path/filepath"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/models"
)

func newModelOpener(mapPath, game string) *modelOpener {
	return &modelOpener{mapPath: mapPath, game: game}
}

// modelOpener finds the models of a map's props.
type modelOpener struct {
	mapPath string
	// game is the game directory that was asked for, or "".
	game string
}

// open opens the models packed into the map and those of the game. Only a game
// directory that was asked for has to be usable.
func (o *modelOpener) open(file bsp.File) (models.Library, error) {
	game := o.game
	if game == "" {
		game = o.findGame()
	}
	library, err := models.Open(file.Pak(), game)
	if err == nil || o.game != "" {
		return library, err
	}

	// A damaged pak or a partial installation should not cost the whole layout.
	for _, try := range []struct {
		pak  []byte
		game string
	}{{file.Pak(), ""}, {nil, game}} {
		if fallback, retry := models.Open(try.pak, try.game); retry == nil {
			return fallback, nil
		}
	}

	return models.Empty(), nil
}

// findGame returns the directory of the game that the map is installed in, or "".
func (o *modelOpener) findGame() string {
	path, err := filepath.Abs(o.mapPath)
	if err != nil {
		return ""
	}
	// Maps are in tf/maps, tf/download/maps or a folder in tf/custom.
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		if _, statErr := os.Stat(filepath.Join(dir, "gameinfo.txt")); statErr == nil {
			return dir
		}
		if dir == filepath.Dir(dir) {
			return ""
		}
	}
}
