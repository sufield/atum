package input

// PathProvider is the input port for retrieving the directory path.
type PathProvider interface {
    GetPath() (string, error)
}
