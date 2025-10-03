package domain

import (
	"io"

	input "project/internal/ports/input"
	portsio "project/internal/ports/io"
	output "project/internal/ports/output"
)

// FileService is the core domain service for reading and processing file lines.
type FileService struct {
	pathProvider input.PathProvider
	factory      portsio.ReaderFactory
	printer      output.Printer
}

// NewFileService creates a new FileService with the given dependencies.
func NewFileService(
	pathProvider input.PathProvider,
	factory portsio.ReaderFactory,
	printer output.Printer,
) *FileService {
	return &FileService{
		pathProvider: pathProvider,
		factory:      factory,
		printer:      printer,
	}
}

// Process reads the file lines, prints them, counts rows, and handles errors.
func (fs *FileService) Process() error {
	path, err := fs.pathProvider.GetPath()
	if err != nil {
		return err
	}

	reader, err := fs.factory.NewLineReader(path)
	if err != nil {
		return err
	}
	defer reader.Close()

	var rowCount int
	var readErr error
	for readErr == nil {
		moar := true
		for moar && readErr == nil {
			chunk, more, err := reader.ReadLine()
			if err != nil {
				readErr = err
				break
			}
			fs.printer.Print(string(chunk))
			moar = more
		}
		// After reading a full line
		if readErr == nil {
			fs.printer.Println()
			rowCount++
		}
	}

	if readErr != nil && readErr != io.EOF {
		return readErr
	}

	fs.printer.Printf("\nRow count: %d\n", rowCount)
	return nil
}
