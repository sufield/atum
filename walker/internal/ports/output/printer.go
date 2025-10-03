package output

// Printer is the output port for printing formatted messages.
type Printer interface {
	Printf(format string, args ...interface{})
	Println(a ...interface{})
}
