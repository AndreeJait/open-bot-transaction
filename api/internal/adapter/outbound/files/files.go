// Package files keeps uploaded images in a folder.
package files

import (
	"context"
	"fmt"
	"os"
	"path"
)

// Dir is a service.FileStore. os.Root keeps every path inside the folder.
type Dir struct{ root *os.Root }

// Open returns a Dir, making the folder if needed.
func Open(name string) (*Dir, error) {
	if err := os.MkdirAll(name, 0o750); err != nil {
		return nil, fmt.Errorf("data folder: %w", err)
	}
	root, err := os.OpenRoot(name)
	if err != nil {
		return nil, fmt.Errorf("data folder: %w", err)
	}
	return &Dir{root}, nil
}

// Save implements service.FileStore.
func (d *Dir) Save(_ context.Context, name string, data []byte) error {
	if err := d.root.MkdirAll(path.Dir(name), 0o750); err != nil {
		return err
	}
	return d.root.WriteFile(name, data, 0o640)
}

// Load implements service.FileStore.
func (d *Dir) Load(_ context.Context, name string) ([]byte, error) { return d.root.ReadFile(name) }

// Delete implements service.FileStore.
func (d *Dir) Delete(_ context.Context, name string) error { return d.root.Remove(name) }
