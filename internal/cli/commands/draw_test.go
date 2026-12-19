package commands

import (
	"bytes"
	"encoding/json"
	stderrors "errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/console"
)

func TestNewDrawCommand_WritesTheLayout(t *testing.T) {
	out := filepath.Join(t.TempDir(), "new", "dir")

	output, err := call(t, NewDrawCommand(), writeMap(t), "--out", out, "--cell", "16")

	if err != nil {
		t.Fatalf("Call() = %v, output %q", err, output)
	}
	raw, err := os.ReadFile(filepath.Join(out, "layout.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Map   string
		Image struct{ Width, Height int }
	}
	if err = json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(out, "layout.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Map != "koth_test" || doc.Image.Width != img.Width || doc.Image.Height != img.Height {
		t.Errorf("document %+v, image %dx%d", doc, img.Width, img.Height)
	}
	for _, want := range []string{"Drawing koth_test", "DONE", "layout.png", "layout.json", "prop_models_missing"} {
		if !strings.Contains(output, want) {
			t.Errorf("output = %q, want %q", output, want)
		}
	}
	if _, statErr := os.Stat(filepath.Join(out, "debug_1_heights.png")); statErr == nil {
		t.Error("debug images were written without --debug")
	}
}

func TestNewDrawCommand_WritesTheDebugImagesAndSummary(t *testing.T) {
	out := t.TempDir()

	output, err := call(t, NewDrawCommand(), writeMap(t), "--out", out, "--debug")

	if err != nil {
		t.Fatalf("Call() = %v, output %q", err, output)
	}
	for _, name := range []string{"debug_1_heights.png", "debug_2_reach.png", "debug_3_entities.png"} {
		if _, statErr := os.Stat(filepath.Join(out, name)); statErr != nil {
			t.Error(statErr)
		}
	}
	for _, want := range []string{"BSP version 20", "Entities", "Grid", "Layout", "Time", "solid props are ignored"} {
		if !strings.Contains(output, want) {
			t.Errorf("output = %q, want %q", output, want)
		}
	}
}

func TestNewDrawCommand_ReadsTheConfig(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "c.json")
	if err := os.WriteFile(config, []byte(`{"units_per_pixel": 16}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if output, err := call(t, NewDrawCommand(), writeMap(t), "--out", dir, "--config", config); err != nil {
		t.Fatalf("Call() = %v, output %q", err, output)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "layout.json"))
	if err != nil || !bytes.Contains(raw, []byte(`"units_per_pixel": 16`)) {
		t.Errorf("layout.json = %s, %v", raw, err)
	}
}

func TestNewDrawCommand_RejectsBadArguments(t *testing.T) {
	path, out := writeMap(t), t.TempDir()
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "accepts 1 arg"},
		{[]string{path}, "--out flag is required"},
		{[]string{path, "extra", "--out", out}, "accepts 1 arg"},
		{[]string{path, "--out", out, "--cell", "1"}, "--cell"},
		{[]string{path, "--out", out, "--cell", "NaN"}, "--cell"},
		{[]string{path, "--out", out, "--nope"}, "nope"},
		{[]string{path, "--out", out, "--config", "missing.json"}, "missing.json"},
	} {
		output, err := call(t, NewDrawCommand(), tc.args...)
		if err == nil || stderrors.Is(err, console.ErrFailure) || !strings.Contains(err.Error()+output, tc.want) {
			t.Errorf("%v: error = %v, output %q, want %q", tc.args, err, output, tc.want)
		}
	}
}

func TestNewDrawCommand_ExplainsFailures(t *testing.T) {
	path, out := writeMap(t), t.TempDir()
	junk := filepath.Join(out, "junk.bsp")
	if err := os.WriteFile(junk, bytes.Repeat([]byte("junk"), 1000), 0o600); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(out, "empty.bsp")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{path, "--out", out, "--game", out}, "game directory"},
		{[]string{filepath.Join(out, "missing.bsp"), "--out", out}, "read map"},
		{[]string{junk, "--out", out}, "VBSP"},
		{[]string{empty, "--out", out}, "read map"},
	} {
		output, err := call(t, NewDrawCommand(), tc.args...)
		if !stderrors.Is(err, console.ErrFailure) || !strings.Contains(output, "FAIL") || !strings.Contains(output, tc.want) {
			t.Errorf("%v: error = %v, output %q, want %q", tc.args, err, output, tc.want)
		}
	}
}
