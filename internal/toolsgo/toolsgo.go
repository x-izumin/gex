package toolsgo

// ToolsGo represents the dependencies as described in tools.go.
type ToolsGo struct {
	// Deps lists the (usually anonymous) imports in tools.go.
	Deps map[string]struct{}

	// Builds lists the dependencies that will be built on go generate ./tools.go.
	// It is a subset of Deps.
	Builds map[string]struct{}
}
