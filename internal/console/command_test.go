package console

import (
	stderrors "errors"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestCommand_RunsTheHandlerWithArgumentsAndFlags(t *testing.T) {
	var (
		gotArgs []string
		name    string
		verbose bool
		quiet   bool
		cell    float64
	)
	cmd := NewCommand("test", func(c Command, args []string) error {
		gotArgs = args
		c.Components().Info("ran " + name)
		return nil
	}).
		StringFlag(&name, "name", "default", "A name.").
		BoolFlagP(&verbose, "verbose", "V", false, "Talk more.").
		BoolFlag(&quiet, "quiet", false, "Talk less.").
		Float64Flag(&cell, "cell", 8, "A size.")

	output, err := call(t, cmd, "a.bsp", "--name", "x", "-V", "--quiet", "--cell", "12.5")

	if err != nil {
		t.Fatalf("Call() = %v", err)
	}
	if !slices.Equal(gotArgs, []string{"a.bsp"}) || !verbose || !quiet || cell != 12.5 {
		t.Errorf("args, verbose, quiet, cell = %q, %t, %t, %g", gotArgs, verbose, quiet, cell)
	}
	if !strings.Contains(output, "INFO") || !strings.Contains(output, "ran x") {
		t.Errorf("output = %q, want the info line", output)
	}
}

func TestCommand_ValidatesArgumentsBeforeTheHandler(t *testing.T) {
	ran := false
	cmd := NewCommand("test", func(Command, []string) error {
		ran = true
		return nil
	}).SetArguments(MinimumArgs(1))

	_, err := call(t, cmd)

	if err == nil || ran {
		t.Errorf("Call() = %v, ran = %t; want an argument error before the handler", err, ran)
	}
}

func TestCommand_DoesNotPrintErrFailure(t *testing.T) {
	cmd := NewCommand("test", func(c Command, _ []string) error {
		c.Components().Error("explained")
		return ErrFailure
	})

	output, err := call(t, cmd)

	if !stderrors.Is(err, ErrFailure) {
		t.Fatalf("Call() = %v, want ErrFailure", err)
	}
	if strings.Count(output, "explained") != 1 || strings.Contains(output, "command failed") {
		t.Errorf("output = %q, want only the handler's explanation", output)
	}
}

func TestCommand_PrintsOtherErrors(t *testing.T) {
	cmd := NewCommand("test", func(Command, []string) error {
		return stderrors.New("disk on fire")
	})

	output, err := call(t, cmd)

	if err == nil || !strings.Contains(strings.ToLower(output), "disk on fire") {
		t.Errorf("Call() = %v, output = %q; want the error printed", err, output)
	}
}

func TestCommand_BuildsTheUseLineAndSubcommands(t *testing.T) {
	sub := NewCommand("sub", func(Command, []string) error { return nil }).
		SetUsage("<file>").
		SetDescription("Does a thing.")
	root := NewCommand("root", func(Command, []string) error { return nil }).AddCommand(sub)

	if sub.CobraCommand().Use != "sub <file>" || sub.Name() != "sub" || sub.Description() != "Does a thing." {
		t.Errorf("Use, Name, Description = %q, %q, %q", sub.CobraCommand().Use, sub.Name(), sub.Description())
	}
	if !root.CobraCommand().HasSubCommands() {
		t.Error("AddCommand() added nothing")
	}
	if _, err := call(t, root, "sub", "x"); err != nil {
		t.Errorf("Call(sub) = %v", err)
	}
}

func TestCommand_SetComponentsReplacesTheComponents(t *testing.T) {
	components := newComponents(nil)
	cmd := NewCommand("test", func(Command, []string) error { return nil })

	cmd.SetComponents(components)

	if cmd.Components() != components {
		t.Error("Components() did not return what SetComponents set")
	}
	if cmd.Output() == nil {
		t.Error("Output() = nil")
	}
	if _, err := call(t, cmd); err != nil || cmd.Context() == nil {
		t.Errorf("Call() = %v, Context() = %v", err, cmd.Context())
	}
}

func TestCommand_ColorSchemeUsesTheTeamColors(t *testing.T) {
	cmd := newCommand(newComponents(nil), nil)

	dark := cmd.colorScheme(lipgloss.LightDark(true))
	light := cmd.colorScheme(lipgloss.LightDark(false))

	if dark.Title != redLight || dark.Command != redLight || dark.Flag != bluSky || dark.Program != bluSky {
		t.Errorf("dark colorScheme() = %+v, want red titles and commands, blue program and flags", dark)
	}
	if light.Title != redTeam || light.Flag != bluTeam {
		t.Errorf("light colorScheme() = %+v, want the darker team colors", light)
	}
}
