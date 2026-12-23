package manager

import (
	"context"

	"github.com/pkg/errors"
)

// ModManager is an implementation of [Interface] for Go Modules.
type ModManager struct {
	executor Executor
}

var _ Interface = (*ModManager)(nil)

// NewModManager creates an [Interface] instance to build tools vendored with Modules.
func NewModManager(executor Executor) *ModManager {
	return &ModManager{
		executor: executor,
	}
}

func (m *ModManager) Add(ctx context.Context, pkgs []string, verbose bool) error {
	args := []string{"get"}
	if verbose {
		args = append(args, "-v")
	}
	args = append(args, pkgs...)
	return errors.WithStack(m.executor.Exec(ctx, "go", args...))
}

func (m *ModManager) Build(ctx context.Context, binPath, pkg string, verbose bool) error {
	args := []string{"build", "-o", binPath}
	if verbose {
		args = append(args, "-v")
	}
	args = append(args, pkg)
	return errors.WithStack(m.executor.Exec(ctx, "go", args...))
}

func (m *ModManager) Sync(ctx context.Context, verbose bool) error {
	args := []string{"mod", "tidy"}
	if verbose {
		args = append(args, "-v")
	}
	return errors.WithStack(m.executor.Exec(ctx, "go", args...))
}
