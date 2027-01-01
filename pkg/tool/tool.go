package tool

import "github.com/x-izumin/gex/internal/modutil"

// Tool represents a go package of a tool dependency.
type Tool struct {
	Path string
	Flag ToolFlag
}

// Name returns an executable name.
func (t Tool) Name() string {
	return modutil.ShortName(t.Path)
}

type ToolFlag int

const (
	// ToolFlagTool indicates that the tool is listed in the tool section of the go.mod file.
	ToolFlagTool ToolFlag = 1 << iota

	// ToolFlagRun indicates that the tool is listed in the import list of the tools.go file.
	ToolFlagRun

	// ToolFlagBuild indicates that the tool is listed as a `//go:generate` directive
	// and will be built when `go generate ./tools.go` is run.
	// It must be used in conjunction with [ToolFlagRun].
	ToolFlagBuild
)
