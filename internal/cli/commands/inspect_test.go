package commands

import (
	stderrors "errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/console"
)

func TestNewInspectCommand_SummarisesTheMap(t *testing.T) {
	output, err := call(t, NewInspectCommand(), writeMap(t))

	if err != nil {
		t.Fatalf("Call() = %v", err)
	}
	for _, want := range []string{"koth_test: BSP version 20", "Lump 0", "Brushes", "Static props", `"info_player_teamspawn"`, `"path_track"`} {
		if !strings.Contains(output, want) {
			t.Errorf("output = %q, want %q", output, want)
		}
	}
}

func TestNewInspectCommand_FailsForAMissingMap(t *testing.T) {
	output, err := call(t, NewInspectCommand(), filepath.Join(t.TempDir(), "missing.bsp"))

	if !stderrors.Is(err, console.ErrFailure) || !strings.Contains(output, "read map") {
		t.Errorf("Call() = %v, output = %q; want a failure", err, output)
	}
}

func TestNewInspectCommand_NeedsOneMap(t *testing.T) {
	if _, err := call(t, NewInspectCommand()); err == nil {
		t.Error("Call() without a map succeeded")
	}
}
