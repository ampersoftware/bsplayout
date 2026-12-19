package commands

import (
	"fmt"

	"github.com/ampersoftware/bsplayout/internal/console"
	"github.com/ampersoftware/bsplayout/pkg/layout"
)

func newResultSummary(result *layout.Result) *resultSummary {
	return &resultSummary{result: result}
}

// resultSummary describes what the stages after parsing found.
type resultSummary struct {
	result *layout.Result
}

// write prints the summary through components.
func (s *resultSummary) write(out console.Components) {
	r := s.result
	st := r.Scene
	out.Detail("Solids", fmt.Sprintf("%d world brushes (%d invisible), %d brushes of %d brush entities",
		st.WorldBrushes, st.ClipBrushes, st.EntityBrushes, st.BrushEntities))
	out.Detail("Other volumes", fmt.Sprintf("%d displacement triangles, %d water brushes, %d lethal triggers",
		st.Triangles, st.WaterBrushes, st.LethalVolumes))
	out.Detail("Props", fmt.Sprintf("%d static, %d dynamic, %d convex pieces", st.Props.Static, st.Props.Dynamic, st.Props.Hulls))
	out.Detail("Props left out", fmt.Sprintf("%d without a model, %d dynamic ones that move", len(st.Props.Missing), st.Props.Moving))
	out.Detail("Grid", fmt.Sprintf("%dx%d cells of %g units, %d floors", r.Grid.Width(), r.Grid.Height(), r.Grid.Cell(), r.Grid.FloorCount()))
	out.Detail("Layout", fmt.Sprintf("%dx%d pixels, %d entities, %d tracks",
		r.Document.Image.Width, r.Document.Image.Height, len(r.Document.Entities), len(r.Document.Tracks)))
}
