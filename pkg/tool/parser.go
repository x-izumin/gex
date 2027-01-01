package tool

import (
	"fmt"
	"go/parser"
	"go/token"
	"strconv"

	"github.com/spf13/afero"
)

// Parser retrieve tool packages from given paths.
type Parser struct {
	fs afero.Fs
}

// NewParser creates a new parser instance.
func NewParser(fs afero.Fs) *Parser {
	return &Parser{
		fs: fs,
	}
}

func (p *Parser) Parse(path string) (*Manifest, error) {
	data, err := afero.ReadFile(p.fs, path)
	if err != nil {
		return nil, fmt.Errorf("reading %q: %w", path, err)
	}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", string(data), parser.ImportsOnly)
	if err != nil {
		return nil, fmt.Errorf("parsing Go source %q: %w", path, err)
	}

	tools := make([]Tool, 0, len(f.Imports))

	for _, s := range f.Imports {
		if pkg, err := strconv.Unquote(s.Path.Value); err == nil {
			tools = append(tools, Tool{Path: pkg, Flag: ToolFlagRun | ToolFlagBuild})
		}
	}

	return NewManifest(tools), nil
}
