package domain

import (
    "os"

    "project/internal/ports/filesystem"
    "project/internal/ports/input"
    "project/internal/ports/output"
)

// DirectoryService is the core domain service for listing and counting files/directories.
type DirectoryService struct {
    pathProvider input.PathProvider
    resolver     filesystem.PathResolver
    walker       filesystem.Walker
    printer      output.Printer
}

// NewDirectoryService creates a new DirectoryService with the given dependencies.
func NewDirectoryService(
    pathProvider input.PathProvider,
    resolver filesystem.PathResolver,
    walker filesystem.Walker,
    printer output.Printer,
) *DirectoryService {
    return &DirectoryService{
        pathProvider: pathProvider,
        resolver:     resolver,
        walker:       walker,
        printer:      printer,
    }
}

// Run processes the directory listing and counting.
func (ds *DirectoryService) Run() error {
    path, err := ds.pathProvider.GetPath()
    if err != nil {
        return err
    }
    if path == "" {
        ds.printer.Println("Please specify a path.")
        return nil
    }

    root, err := ds.resolver.Abs(path)
    if err != nil {
        ds.printer.Printf("Cannot get absolute path: %v\n", err)
        return err
    }

    ds.printer.Printf("Listing files in %s\n", root)

    var c struct {
        files int
        dirs  int
    }

    err = ds.walker.Walk(root, func(p string, info os.FileInfo, walkErr error) error {
        if walkErr != nil {
            return walkErr
        }
        if info.IsDir() {
            c.dirs++
        } else {
            c.files++
        }
        ds.printer.Printf("- %s\n", p)
        return nil
    })
    if err != nil {
        return err
    }

    ds.printer.Printf("Total: %d files in %d directories\n", c.files, c.dirs)
    return nil
}
