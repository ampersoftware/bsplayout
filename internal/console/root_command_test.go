package console

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestRootCommand_PrintsTheVersion(t *testing.T) {
	output, err := call(t, NewRootCommand("bsplayout", "1.2.3"), "--version")

	if err != nil || !strings.Contains(output, "bsplayout version 1.2.3") {
		t.Errorf("Call(--version) = %v, %q; want the version", err, output)
	}
}

func TestRootCommand_PrefersTheStampedVersionOverTheModuleVersion(t *testing.T) {
	root := NewRootCommand("bsplayout", "1.2.3")
	root.(*rootCommand).buildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: "v9.9.9"}}, true
	}

	output, err := call(t, root, "--version")

	if err != nil || !strings.Contains(output, "bsplayout version 1.2.3") {
		t.Errorf("Call(--version) = %v, %q; want version 1.2.3", err, output)
	}
}

func TestRootCommand_FallsBackToTheModuleVersionWithoutAStampedOne(t *testing.T) {
	root := NewRootCommand("bsplayout", "")
	root.(*rootCommand).buildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: "v1.4.0"}}, true
	}

	output, err := call(t, root, "--version")

	if err != nil || !strings.Contains(output, "bsplayout version 1.4.0") {
		t.Errorf("Call(--version) = %v, %q; want version 1.4.0", err, output)
	}
}

func TestRootCommand_PrintsDevForADevelopmentBuild(t *testing.T) {
	root := NewRootCommand("bsplayout", "")
	root.(*rootCommand).buildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, true
	}

	output, err := call(t, root, "-v")

	if err != nil || !strings.Contains(output, "bsplayout version dev") {
		t.Errorf("Call(-v) = %v, %q; want version dev", err, output)
	}
}

func TestRootCommand_PrintsDevWithoutBuildInfo(t *testing.T) {
	root := NewRootCommand("bsplayout", "")
	root.(*rootCommand).buildInfo = func() (*debug.BuildInfo, bool) { return nil, false }

	output, err := call(t, root, "-v")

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
