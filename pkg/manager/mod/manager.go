package mod

import (
	"github.com/x-izumin/gex/pkg/manager"
)

// NewManager creates a manager.Interface instance to build tools vendored with Modules.
//
// Deprecated: Use [manager.NewModManager] instead.
func NewManager(executor manager.Executor) manager.Interface {
	return manager.NewModManager(executor)
}
