package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestModelOpener_FindsTheGameAMapIsIn(t *testing.T) {
	game := t.TempDir()
	if err := os.WriteFile(filepath.Join(game, "gameinfo.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	maps := filepath.Join(game, "download", "maps")
	if err := os.MkdirAll(maps, 0o755); err != nil {
		t.Fatal(err)
	}

	if got := newModelOpener(filepath.Join(maps, "x.bsp"), "").findGame(); got != game {
		t.Errorf("findGame() = %q, want %q", got, game)
	}
	if got := newModelOpener(filepath.Join(t.TempDir(), "x.bsp"), "").findGame(); got != "" {
		t.Errorf("findGame() outside a game = %q", got)
	}
}

func TestModelOpener_FallsBackWhenTheFoundGameIsUnusable(t *testing.T) {
	file, err := bsp.Parse(bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}},
		Boxes:    []bsptest.Box{{Maxs: bsptest.Vec{1, 1, 1}}},
		Pak:      []byte("not a zip"),
	}.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	game := t.TempDir()
	// The game has a gameinfo.txt but its VPK is damaged.
	for name, data := range map[string][]byte{"gameinfo.txt": nil, "tf2_misc_dir.vpk": []byte("junk")} {
		if err = os.WriteFile(filepath.Join(game, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	library, err := newModelOpener(filepath.Join(game, "x.bsp"), "").open(file)
	if err != nil || library == nil {
		t.Fatalf("open() = %v, %v; want a fallback", library, err)
	}
	_ = library.Close()

	if _, err = newModelOpener("x.bsp", game).open(file); err == nil {
		t.Error("open() accepted a broken game that was asked for")
	}
}
