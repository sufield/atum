package output

import "fmt"

// ConsolePrinter is the adapter implementing the Printer port using the standard console.
type ConsolePrinter struct{}

// Printf implements the Printer interface using fmt.Printf.
func (c *ConsolePrinter) Printf(format string, args ...interface{}) {
	fmt.Printf(format, args...)
}
