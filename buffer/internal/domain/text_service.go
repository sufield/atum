package domain

import (
	"bytes"

	"bufferex/internal/ports/output"
)

// TextService is the core domain service for processing texts and reporting buffer metrics.
type TextService struct {
	printer output.Printer
}

// NewTextService creates a new TextService with the given printer.
func NewTextService(printer output.Printer) *TextService {
	return &TextService{printer: printer}
}

// ProcessTexts processes the given texts using a buffer and prints the length and capacity after each write.
func (ts *TextService) ProcessTexts(texts []string) {
	buf := bytes.NewBuffer(make([]byte, 26))
	for i := range texts {
		buf.Reset()
		buf.WriteString(texts[i])
		ts.printer.Printf("Length: %d \tCapacity: %d\n", buf.Len(), buf.Cap())
	}
}
