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

	var deps []string

	for _, s := range f.Imports {
		if pkg, err := strconv.Unquote(s.Path.Value); err == nil {
			deps = append(deps, pkg)
		}
	}

	buildsSet := make(map[string]struct{})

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
				buildsSet[path] = struct{}{}
			}
		}
	}

	var builds []string
	for _, path := range deps {
		if _, ok := buildsSet[path]; ok {
			builds = append(builds, path)
		}
	}

	return ToolsGo{
		Deps:   deps,
		Builds: builds,
	}, nil
}
