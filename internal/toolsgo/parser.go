package toolsgo

import (
	"fmt"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
)

// ParseToolsGo parses tools.go.
func ParseToolsGo(src string) (ToolsGo, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "tools.go", src, parser.ParseComments)
	if err != nil {
		return ToolsGo{}, fmt.Errorf("parsing tools.go: %w", err)
	}

	deps := make(map[string]struct{}, len(f.Imports))

	for _, s := range f.Imports {
		if pkg, err := strconv.Unquote(s.Path.Value); err == nil {
			deps[pkg] = struct{}{}
		}
	}

	builds := make(map[string]struct{}, len(deps))

	for _, c := range f.Comments {
		for _, t := range c.List {
			if !strings.HasPrefix(t.Text, "//go:generate") {
				continue
			}

			parts := strings.Fields(t.Text)
			if len(parts) == 6 &&
				parts[0] == "//go:generate" &&
				parts[1] == "go" &&
				parts[2] == "build" &&
				parts[3] == "-v" &&
				strings.HasPrefix(parts[4], "-o=./bin/") &&
				!strings.HasPrefix(parts[5], "-") {
				path := parts[5]
				// In old gex, it was quoted
				if unq, err := strconv.Unquote(path); err == nil && strings.HasPrefix(path, "\"") {
					path = unq
				}
				// The vendor prefix was prepended in Dep mode
				if cut, ok := strings.CutPrefix(path, "./vendor/"); ok {
					path = cut
				}
				if _, ok := deps[path]; ok {
					builds[path] = struct{}{}
				}
			}
		}
	}

	return ToolsGo{
		Deps:   deps,
		Builds: builds,
	}, nil
}
