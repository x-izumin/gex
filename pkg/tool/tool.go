package tool

import "path/filepath"

// Tool represents a go package of a tool dependency.
type Tool string

// Name returns an executable name.
func (t Tool) Name() string {
	last := filepath.Base(string(t))
	if isVersionElement(last) {
		// git.example.com/foo/bar/v2 => bar
		dir := filepath.Dir(string(t))
		return filepath.Base(dir)
	}
	return last
}
