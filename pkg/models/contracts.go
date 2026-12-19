// Package models finds the collision of studio models: in the files packed into
// the map and, when the game is installed, in its archives. Like the map, all
// of these files are untrusted input.
package models

// Library loads models and remembers them.
type Library interface {
	// Load returns the collision of a model such as
	// "models/props_farm/crate.mdl". The error is fs.ErrNotExist when no
	// source has the model.
	Load(name string) (Model, error)
	// Close releases the archives.
	Close() error
}

// Source is one place a Library looks for files: the pak lump, a VPK archive
// or a directory.
type Source interface {
	// Read returns a file by its normalized name. Errors other than
	// fs.ErrNotExist mean that the file is there but damaged.
	Read(name string) ([]byte, error)
	// Close releases what the source holds open.
	Close() error
}
