package geom

// Stats counts what Build put in the scene.
type Stats struct {
	WorldBrushes, WaterBrushes, ClipBrushes int
	BrushEntities, EntityBrushes            int
	Triangles                               int
	LethalVolumes                           int
	// TreeCells counts the solids carved from the BSP trees of a GoldSrc map,
	// and DroppedCells those of its leaves that enclosed nothing.
	TreeCells, DroppedCells int
	// Hull0Only is set for GoldSrc maps, whose player clips only exist in the
	// trees of the bigger hulls, which are not read.
	Hull0Only bool
	Props     PropStats
	// Skipped lists brush entities that could block but are not static.
	Skipped []string
}
