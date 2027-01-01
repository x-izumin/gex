package manifestset

import (
	"errors"
	"fmt"

	"github.com/spf13/afero"
	"github.com/x-izumin/gex/internal/gomod"
	"github.com/x-izumin/gex/internal/toolsgo"
)

func ReadManifestSet(fs afero.Fs, modRoot string) (*ManifestSet, error) {
	goModSrc, err := afero.ReadFile(fs, modRoot+"/go.mod")
	if err != nil {
		return nil, fmt.Errorf("reading go.mod: %w", err)
	}
	goMod, err := gomod.ParseGoMod(string(goModSrc))
	if err != nil {
		return nil, fmt.Errorf("parsing go.mod: %w", err)
	}

	var toolsGo toolsgo.ToolsGo
	toolsGoSrc, err := afero.ReadFile(fs, modRoot+"/tools.go")
	if errors.Is(err, afero.ErrFileNotFound) { //nolint:gocritic
		// Empty toolsGo
	} else if err != nil {
		return nil, fmt.Errorf("reading tools.go: %w", err)
	} else {
		toolsGo, err = toolsgo.ParseToolsGo(string(toolsGoSrc))
		if err != nil {
			return nil, fmt.Errorf("parsing tools.go: %w", err)
		}
	}

	s := &ManifestSet{
		goMod:   goMod,
		toolsGo: toolsGo,
	}
	s.buildToolMap()
	return s, nil
}
