package filesystem

import (
	"path/filepath"

	ports "project/internal/ports/filesystem"
)

// OSPathResolver is the adapter for resolving paths using the OS file system.
type OSPathResolver struct{}

// NewOSPathResolver creates a new OSPathResolver.
func NewOSPathResolver() ports.PathResolver {
	return &OSPathResolver{}
}

// Abs implements the PathResolver interface.
func (o *OSPathResolver) Abs(path string) (string, error) {
	return filepath.Abs(path)
}
