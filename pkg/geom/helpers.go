package geom

import "github.com/ampersoftware/bsplayout/pkg/bsp"

// NewScene returns an empty scene.
func NewScene() Scene {
	return newScene()
}

// Build collects the collision geometry of a map.
func Build(file bsp.File, options Options) (Scene, Stats, error) {
	b := newBuilder(file, options, newScene())
	if err := b.build(); err != nil {
		return nil, b.stats, err
	}

	return b.scene, b.stats, nil
}
