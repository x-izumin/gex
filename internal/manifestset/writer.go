package manifestset

import (
	"errors"
	"fmt"

	"github.com/spf13/afero"
)

func (s *ManifestSet) Write(fs afero.Fs, modRoot string) error {
	s.buildFromToolMap()

	goModSrc := s.goMod.Generate()
	err := afero.WriteFile(fs, modRoot+"/go.mod", []byte(goModSrc), 0o644)
	if err != nil {
		return fmt.Errorf("writing go.mod back: %w", err)
	}

	if len(s.toolsGo.Builds) > 0 {
		toolsGoSrc := s.toolsGo.Generate()
		err := afero.WriteFile(fs, modRoot+"/tools.go", []byte(toolsGoSrc), 0o644)
		if err != nil {
			return fmt.Errorf("writing tools.go back: %w", err)
		}
	} else {
		err := fs.Remove(modRoot + "/tools.go")
		if err != nil && !errors.Is(err, afero.ErrFileNotFound) {
			return fmt.Errorf("removing tools.go: %w", err)
		}
	}
	return nil
}
