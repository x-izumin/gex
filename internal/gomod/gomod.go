package gomod

// GoMod contains result of partial parsing of `go.mod`.
type GoMod struct {
	// origSrc is the original source passed to the parser.
	origSrc string

	// origTools is the original list of tools extracted from [origSrc].
	origTools []string

	// prefix is the part of the original source that comes before the tools section.
	prefix string

	// suffix is the part of the original source that comes after the tools section.
	suffix string

	// tools is the list of tools extracted from the tools section.
	tools []string
}

func (gm *GoMod) Tools() []string {
	return gm.tools
}

func (gm *GoMod) SetTools(tools []string) {
	gm.tools = tools
}
