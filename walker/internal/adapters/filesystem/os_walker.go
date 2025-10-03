package filesystem

import (
	"os"
	"path/filepath"

	ports "project/internal/ports/filesystem"
)

// OSWalker is the adapter for walking the file system using filepath.Walk.
type OSWalker struct{}

// NewOSWalker creates a new OSWalker.
func NewOSWalker() ports.Walker {
	return &OSWalker{}
}

// Walk implements the Walker interface.
func (o *OSWalker) Walk(root string, fn ports.WalkFunc) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		// Delegate to the port's WalkFunc, converting types implicitly since signatures match.
		return fn(path, info, err)
	})
}
