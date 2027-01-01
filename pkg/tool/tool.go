package tool

import (
	"fmt"
	"strings"

	"github.com/x-izumin/gex/internal/modutil"
)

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

func (f ToolFlag) GoString() string {
	var elems []string
	if f&ToolFlagTool != 0 {
		elems = append(elems, "tool.ToolFlagTool")
		f &^= ToolFlagTool
	}
	if f&ToolFlagRun != 0 {
		elems = append(elems, "tool.ToolFlagRun")
		f &^= ToolFlagRun
	}
	if f&ToolFlagBuild != 0 {
		elems = append(elems, "tool.ToolFlagBuild")
		f &^= ToolFlagBuild
	}
	if len(elems) == 0 || f != 0 {
		elems = append(elems, fmt.Sprintf("0x%x", f))
	}
	return strings.Join(elems, "|")
}
