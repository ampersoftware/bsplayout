package models

func newCachedModel(model Model, err error) cachedModel {
	return cachedModel{model: model, err: err}
}

// cachedModel is the outcome of loading one model, kept so that each model is
// read once.
type cachedModel struct {
	model Model
	err   error
}
