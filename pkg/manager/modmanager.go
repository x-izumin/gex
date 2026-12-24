package manager

import (
	"context"
	"fmt"
)

// ModManager is an implementation of [Interface] for Go Modules.
type ModManager struct {
	executor Executor
}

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
	err := m.executor.Exec(ctx, "go", args...)
	if err != nil {
		return fmt.Errorf("go get: %w", err)
	}
	return nil
}

func (m *ModManager) Build(ctx context.Context, binPath, pkg string, verbose bool) error {
	args := []string{"build", "-o", binPath}
	if verbose {
		args = append(args, "-v")
	}
	args = append(args, pkg)
	err := m.executor.Exec(ctx, "go", args...)
	if err != nil {
		return fmt.Errorf("go build: %w", err)
	}
	return nil
}

func (m *ModManager) Sync(ctx context.Context, verbose bool) error {
	args := []string{"mod", "tidy"}
	if verbose {
		args = append(args, "-v")
	}
	err := m.executor.Exec(ctx, "go", args...)
	if err != nil {
		return fmt.Errorf("go mod tidy: %w", err)
	}
	return nil
}
