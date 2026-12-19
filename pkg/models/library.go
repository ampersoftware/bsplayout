package models

import (
	stderrors "errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

const (
	// maxFileSize is far above the largest physics mesh of the game.
	maxFileSize = 32 << 20
	// maxTotalSize caps what one library unpacks.
	maxTotalSize = 1 << 30
)

var _ Library = (*library)(nil)

func newLibrary(sources []Source) *library {
	return &library{sources: sources, cache: map[string]cachedModel{}, budget: maxTotalSize, filter: newPathFilter()}
}

// library loads models from its sources, first one first.
type library struct {
	sources []Source
	cache   map[string]cachedModel
	budget  int64
	filter  pathFilter
}

func (l *library) Close() error {
	var errs []error
	for _, s := range l.sources {
		errs = append(errs, s.Close())
	}

	return stderrors.Join(errs...)
}

func (l *library) Load(name string) (Model, error) {
	name = l.filter.normalize(name)
	c, ok := l.cache[name]
	if !ok {
		c = newCachedModel(l.load(name))
		l.cache[name] = c
	}

	return c.model, c.err
}

// load reads a model and its physics mesh.
func (l *library) load(name string) (Model, error) {
	data, err := l.read(name)
	if err != nil {
		return Model{}, err
	}
	m, err := newMDLParser(data).parse()
	if err != nil {
		return Model{}, fmt.Errorf("%w: %s: %w", ErrMalformed, name, err)
	}

	name = strings.TrimSuffix(name, path.Ext(name)) + ".phy"
	data, err = l.read(name)
	if stderrors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return Model{}, err
	}
	if m.Hulls, err = newPHYParser(data).parse(); err != nil {
		return Model{}, fmt.Errorf("%w: %s: %w", ErrMalformed, name, err)
	}

	return m, nil
}

// read returns a file from the first source that has it.
func (l *library) read(name string) ([]byte, error) {
	for _, s := range l.sources {
		data, err := s.Read(name)
		if stderrors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if l.budget -= int64(len(data)); l.budget < 0 {
			return nil, fmt.Errorf("%w: %s: the models are larger than %d bytes together", ErrTooLarge, name, maxTotalSize)
		}

		return data, nil
	}

	return nil, fmt.Errorf("%s: %w", name, fs.ErrNotExist)
}
