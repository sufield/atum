package filesystem

// PathResolver is the port for resolving absolute paths.
type PathResolver interface {
    Abs(path string) (string, error)
}
