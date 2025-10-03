package output

import "fmt"

// ConsolePrinter is the adapter implementing the Printer port using the standard console.
type ConsolePrinter struct{}

// Print implements the Printer interface using fmt.Print.
func (c *ConsolePrinter) Print(a ...interface{}) {
	fmt.Print(a...)
}

// Println implements the Printer interface using fmt.Println.
func (c *ConsolePrinter) Println(a ...interface{}) {
	fmt.Println(a...)
}

// Printf implements the Printer interface using fmt.Printf.
func (c *ConsolePrinter) Printf(format string, a ...interface{}) {
	fmt.Printf(format, a...)
}
