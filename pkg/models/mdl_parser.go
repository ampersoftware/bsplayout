package models

import stderrors "errors"

// Offsets in studiohdr_t from public/studio.h.
const (
	mdlSignature   = "IDST"
	mdlHullMin     = 104
	mdlHullMax     = 116
	mdlContents    = 332
	mdlMinimumSize = 336
)

func newMDLParser(data []byte) *mdlParser {
	return &mdlParser{data: blob(data)}
}

// mdlParser reads the header of a studio model.
type mdlParser struct {
	data blob
}

// parse returns the model without its hulls, which are in the .phy file.
func (p *mdlParser) parse() (Model, error) {
	if len(p.data) < mdlMinimumSize || string(p.data[:4]) != mdlSignature {
		return Model{}, stderrors.New("not a studio model")
	}
	m := newModel(p.data.i32(mdlContents), p.data.vec(mdlHullMin), p.data.vec(mdlHullMax))
	if !m.Mins.Valid() || !m.Maxs.Valid() {
		return Model{}, stderrors.New("invalid bounds")
	}

	return m, nil
}
