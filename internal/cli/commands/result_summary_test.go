package commands

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/console"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
	"github.com/ampersoftware/bsplayout/pkg/layout"
)

func TestResultSummary_DescribesEveryStage(t *testing.T) {
	data, err := bsp.Open(writeMap(t))
	if err != nil {
		t.Fatal(err)
	}
	result, err := layout.Generate("m", data, nil, 16, layout.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	cmd := console.NewCommand("x", nil)
	cmd.SetOutput(&output)

	newResultSummary(result).write(cmd.Components())

	for _, want := range []string{"1 world brushes", "Props", "1 without a model", "cells of 16 units", "2 entities, 1 tracks"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("output = %q, want %q", output.String(), want)
		}
	}
}
