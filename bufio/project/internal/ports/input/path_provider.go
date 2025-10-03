package input

// PathProvider is the input port for retrieving the file path.
type PathProvider interface {
    GetPath() (string, error)
}