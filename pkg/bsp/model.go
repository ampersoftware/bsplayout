package bsp

func newModel(mins, maxs Vec3, headNode int32) Model {
	return Model{Mins: mins, Maxs: maxs, HeadNode: headNode}
}

// Model is a dmodel_t. Model 0 is the world.
type Model struct {
	Mins, Maxs Vec3
	HeadNode   int32
}
