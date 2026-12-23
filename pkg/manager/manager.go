package manager

import "context"

// Interface defines the interface for [ModManager].
//
// Deprecated: Use *[ModManager] directly.
type Interface interface {
	Add(ctx context.Context, pkgs []string, verbose bool) error
	Build(ctx context.Context, binPath, pkg string, verbose bool) error
	Sync(ctx context.Context, verbose bool) error
}
