package manifestset

import (
	"cmp"
	"slices"

	"github.com/x-izumin/gex/internal/gomod"
	"github.com/x-izumin/gex/internal/toolsgo"
)

const indexMultiplier = 65536

type ManifestSet struct {
	ToolMap map[string]ToolData

	goMod         *gomod.GoMod
	toolsGo       toolsgo.ToolsGo
	maxGoModIndex int
}

func (s *ManifestSet) FreshGoModIndex() int {
	s.maxGoModIndex += indexMultiplier
	return s.maxGoModIndex
}

func (s *ManifestSet) buildToolMap() {
	s.ToolMap = make(map[string]ToolData)
	s.maxGoModIndex = 0

	for _, toolName := range s.goMod.Tools() {
		td := s.ToolMap[toolName]
		if td.GoModIndex == 0 {
			s.maxGoModIndex += indexMultiplier
			td.GoModIndex = s.maxGoModIndex
		}
		s.ToolMap[toolName] = td
	}

	for toolName := range s.toolsGo.Deps {
		td := s.ToolMap[toolName]
		td.InToolsGo = true
		s.ToolMap[toolName] = td
	}
	for toolName := range s.toolsGo.Builds {
		td := s.ToolMap[toolName]
		if td.InToolsGo {
			td.Builds = true
			s.ToolMap[toolName] = td
		}
	}
}

func (s *ManifestSet) buildFromToolMap() {
	goModTools := make([]string, 0, len(s.ToolMap))
	toolsGoDeps := make(map[string]struct{}, len(s.ToolMap))
	toolsGoBuilds := make(map[string]struct{}, len(s.ToolMap))
	for toolName, td := range s.ToolMap {
		if td.GoModIndex > 0 {
			goModTools = append(goModTools, toolName)
		}
		if td.InToolsGo {
			toolsGoDeps[toolName] = struct{}{}
			if td.Builds {
				toolsGoBuilds[toolName] = struct{}{}
			}
		}
	}
	slices.SortFunc(goModTools, func(a, b string) int {
		c := cmp.Compare(s.ToolMap[a].GoModIndex, s.ToolMap[b].GoModIndex)
		if c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	s.goMod.SetTools(goModTools)
	s.toolsGo = toolsgo.ToolsGo{
		Deps:   toolsGoDeps,
		Builds: toolsGoBuilds,
	}
}

// ToolData represents the state of the tool in the manifest set.
type ToolData struct {
	// GoModIndex represents the relative order of the tool in the go.mod tools list.
	// It is zero if the tool is not present in the go.mod tools list.
	GoModIndex int

	// InToolsGo is true if the tool is present in the tools.go deps list.
	InToolsGo bool

	// Builds indicates whether the tool is configured to be built on go generate
	// in the tools.go deps list.
	// It is only effective if [ToolData.InToolsGo] is true.
	Builds bool
}
