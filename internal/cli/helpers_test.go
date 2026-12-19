package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewApplication_RegistersEveryCommand(t *testing.T) {
	app := NewApplication("1.0.0")
	var output bytes.Buffer
	app.SetOutput(&output)

	if err := app.Call(t.Context(), "--help"); err != nil {
		t.Fatalf("Call(--help) = %v", err)
	}

	for _, want := range []string{"draw", "inspect"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("help = %q, want %q listed", output.String(), want)
		}
	}
}

func TestNewApplication_PrintsTheVersion(t *testing.T) {
	app := NewApplication("1.2.3")
	var output bytes.Buffer
	app.SetOutput(&output)

	if err := app.Call(t.Context(), "--version"); err != nil || !strings.Contains(output.String(), "bsplayout version 1.2.3") {
		t.Errorf("Call(--version) = %v, %q", err, output.String())
	}
}
