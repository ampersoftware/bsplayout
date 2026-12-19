package console

import (
	"strings"
	"testing"
)

func TestRootCommand_PrintsTheVersion(t *testing.T) {
	output, err := call(t, NewRootCommand("bsplayout", "1.2.3"), "--version")

	if err != nil || !strings.Contains(output, "bsplayout version 1.2.3") {
		t.Errorf("Call(--version) = %v, %q; want the version", err, output)
	}
}

func TestRootCommand_PrintsDevWithoutAVersion(t *testing.T) {
	output, err := call(t, NewRootCommand("bsplayout", ""), "-v")

	if err != nil || !strings.Contains(output, "bsplayout version dev") {
		t.Errorf("Call(-v) = %v, %q; want version dev", err, output)
	}
}

func TestRootCommand_PrintsTheHelpByDefault(t *testing.T) {
	root := NewRootCommand("bsplayout", "1.0.0").
		SetDescription("Draw maps.").
		AddCommand(NewCommand("draw", func(Command, []string) error { return nil }).SetDescription("Draw a layout."))

	output, err := call(t, root)

	if err != nil || !strings.Contains(output, "Draw a layout.") {
		t.Errorf("Call() = %v, %q; want the help listing draw", err, output)
	}
}
