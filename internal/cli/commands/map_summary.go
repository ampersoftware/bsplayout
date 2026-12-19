package commands

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ampersoftware/bsplayout/internal/console"
	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func newMapSummary(name string, file bsp.File) *mapSummary {
	return &mapSummary{name: name, file: file}
}

// mapSummary describes a parsed map file.
type mapSummary struct {
	name string
	file bsp.File
}

// write prints the summary through components.
func (s *mapSummary) write(out console.Components) {
	f := s.file
	out.Info(fmt.Sprintf("%s: BSP version %d, revision %d", s.name, f.Version(), f.Revision()))

	for i, l := range f.Lumps() {
		if l.Length == 0 {
			continue
		}
		value := fmt.Sprintf("version %d, %d bytes", l.Version, l.Length)
		if l.Compressed() {
			value += fmt.Sprintf(" (LZMA, %d unpacked)", l.UncompressedSize)
		}
		out.Detail(fmt.Sprintf("Lump %d", i), value)
	}
	for _, count := range []struct {
		label string
		n     int
	}{
		{"Planes", len(f.Planes())}, {"Brushes", len(f.Brushes())}, {"Brush sides", len(f.BrushSides())},
		{"Models", len(f.Models())}, {"Displacements", len(f.Displacements())}, {"Static props", len(f.StaticProps())},
		{"Entities", len(f.Entities())},
	} {
		out.Detail(count.label, strconv.Itoa(count.n))
	}
	if err := f.StaticPropError(); err != nil {
		out.Caution("Static props", err.Error())
	}
	if err := f.PakError(); err != nil {
		out.Caution("Pak", err.Error())
	}

	counts := map[string]int{}
	var classes []string
	for _, e := range f.Entities() {
		c := e.ClassName()
		if counts[c]++; counts[c] == 1 {
			classes = append(classes, c)
		}
	}
	slices.Sort(classes)
	for _, c := range classes {
		out.Detail(strconv.Quote(c), strconv.Itoa(counts[c]))
	}
}
