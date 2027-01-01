package gomod

import (
	"slices"
	"strings"
)

func (gm *GoMod) Generate() string {
	if slices.Equal(gm.tools, gm.origTools) {
		return gm.origSrc
	}

	var sb strings.Builder
	sb.WriteString(gm.prefix)
	if len(gm.tools) > 1 {
		sb.WriteString("tool (\n")
		for _, tool := range gm.tools {
			sb.WriteString("\t")
			sb.WriteString(tool)
			sb.WriteString("\n")
		}
		sb.WriteString(")\n")
	} else if len(gm.tools) == 1 {
		sb.WriteString("tool ")
		sb.WriteString(gm.tools[0])
		sb.WriteString("\n")
	}
	sb.WriteString(gm.suffix)
	return sb.String()
}
