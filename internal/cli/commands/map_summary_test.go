package commands

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
	"github.com/ampersoftware/bsplayout/internal/console"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestMapSummary_CountsEntitiesByClassInOrder(t *testing.T) {
	file, err := bsp.Parse(bsptest.Map{
		Entities: [][]string{{"classname", "worldspawn"}, {"classname", "b"}, {"classname", "a"}, {"classname", "b"}},
		Boxes:    []bsptest.Box{{Maxs: bsptest.Vec{1, 1, 1}}},
		Compress: true,
	}.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	cmd := console.NewCommand("x", nil)
	cmd.SetOutput(&output)

	newMapSummary("m", file).write(cmd.Components())

	text := output.String()
	a, b := strings.Index(text, `"a"`), strings.Index(text, `"b"`)
	if a < 0 || b < a || !strings.Contains(text[b:], "2") {
		t.Errorf("output = %q, want a before b, which has 2", text)
	}
	if !strings.Contains(text, "LZMA") {
		t.Errorf("output = %q, want the compressed lumps marked", text)
	}
}
