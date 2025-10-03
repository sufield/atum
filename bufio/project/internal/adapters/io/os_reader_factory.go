package io

import (
	"bufio"
	"os"

	ports "project/internal/ports/io"
)

// OSReaderFactory is the adapter for creating line readers using the OS file system.
type OSReaderFactory struct{}

// NewOSReaderFactory creates a new OSReaderFactory.
func NewOSReaderFactory() ports.ReaderFactory {
	return &OSReaderFactory{}
}

// NewLineReader implements the ReaderFactory interface.
func (o *OSReaderFactory) NewLineReader(path string) (ports.LineReader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	r := bufio.NewReader(f)
	return &OSLineReader{r: r, f: f}, nil
}

// OSLineReader is the concrete implementation of LineReader.
type OSLineReader struct {
	r *bufio.Reader
	f *os.File
}

// ReadLine implements the LineReader interface.
func (o *OSLineReader) ReadLine() ([]byte, bool, error) {
	return o.r.ReadLine()
}

// Close implements the LineReader interface.
func (o *OSLineReader) Close() error {
	return o.f.Close()
}
