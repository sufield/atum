package filesystem

import "os"

// WalkFunc is the function signature for the walker callback.
type WalkFunc func(path string, info os.FileInfo, err error) error

// Walker is the port for walking the file system tree.
type Walker interface {
    Walk(root string, fn WalkFunc) error
}
