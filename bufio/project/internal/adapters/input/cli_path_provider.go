package input

import (
	"errors"
	"os"

	ports "project/internal/ports/io"
)

// CLIPathProvider is the adapter for reading the path from command-line arguments.
type CLIPathProvider struct{}

// NewCLIPathProvider creates a new CLIPathProvider.
func NewCLIPathProvider() ports.PathProvider {
	return &CLIPathProvider{}
}

// GetPath implements the PathProvider interface.
func (c *CLIPathProvider) GetPath() (string, error) {
	if len(os.Args) != 2 {
		return "", errors.New("Please specify a path.")
	}
	return os.Args[1], nil
}
