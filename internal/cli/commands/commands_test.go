package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/internal/console"
)

// call runs cmd with args, writing to a buffer, and returns what it wrote.
func call(t *testing.T, cmd console.Command, args ...string) (string, error) {
	t.Helper()
	var output bytes.Buffer
	cmd.SetOutput(&output)
	err := cmd.Call(t.Context(), args...)
	return output.String(), err
}

// writeMap writes a small map with one spawn into a new directory, as
// koth_test.bsp.
func writeMap(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "koth_test.bsp")
	data := bsptest.Map{
		Entities: [][]string{
			{"classname", "worldspawn"},
			{"classname", "info_player_teamspawn", "origin", "0 0 1", "TeamNum", "2"},
			{"classname", "team_control_point", "origin", "100 0 0", "targetname", "cp"},
			{"classname", "path_track", "targetname", "a", "target", "b", "origin", "-100 0 0"},
			{"classname", "path_track", "targetname", "b", "origin", "100 0 0"},
		},
		Boxes: []bsptest.Box{{Mins: bsptest.Vec{-256, -256, -16}, Maxs: bsptest.Vec{256, 256, 0}}},
		Props: []bsptest.Prop{{Origin: bsptest.Vec{50, 50, 0}}},
	}.Bytes()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}
