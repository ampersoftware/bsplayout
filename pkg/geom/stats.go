package geom

// Stats counts what Build put in the scene.
type Stats struct {
	WorldBrushes, WaterBrushes, ClipBrushes int
	BrushEntities, EntityBrushes            int
	Triangles                               int
	LethalVolumes                           int
	Props                                   PropStats
	// Skipped lists brush entities that could block but are not static.
	Skipped []string
}
