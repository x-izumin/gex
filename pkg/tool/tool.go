package tool

import "github.com/x-izumin/gex/internal/modutil"

// Tool represents a go package of a tool dependency.
type Tool string

// Name returns an executable name.
func (t Tool) Name() string {
	return modutil.ShortName(string(t))
}
