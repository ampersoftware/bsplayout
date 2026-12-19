package models

import (
	"path"
	"strings"
)

func newPathFilter() pathFilter {
	return pathFilter{}
}

// pathFilter puts file names in the form the sources use and picks the ones a
// library ever reads.
type pathFilter struct{}

// normalize returns the lower-cased, slash-separated and cleaned name.
func (pathFilter) normalize(name string) string {
	return path.Clean(strings.ToLower(strings.ReplaceAll(name, `\`, "/")))
}

// wanted reports whether the library ever reads a file of this name.
func (pathFilter) wanted(name string) bool {
	ext := path.Ext(name)

	return ext == ".mdl" || ext == ".phy"
}
