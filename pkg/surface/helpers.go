package surface

import (
	"github.com/ampersoftware/bsplayout/pkg/geom"
	"github.com/ampersoftware/bsplayout/pkg/walk"
)

// Build samples the floors under every reached position of the grid. The scene
// must be indexed.
func Build(scene geom.Scene, grid walk.Grid, options Options) (Map, error) {
	m, err := newBuilder(scene, grid).build(options)
	if err != nil {
		return nil, err
	}

	return m, nil
}
