package io

// LineReader is the port for reading lines from a buffered reader.
type LineReader interface {
	ReadLine() ([]byte, bool, error)
	Close() error
}

// ReaderFactory is the port for creating a new LineReader from a path.
type ReaderFactory interface {
	NewLineReader(path string) (LineReader, error)
}
