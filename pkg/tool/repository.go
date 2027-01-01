package tool

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/x-izumin/gex/pkg/manager"
)

// Repository is an interface for managing and operating tools
type Repository struct {
	*Config

	parser   *Parser
	writer   *Writer
	executor manager.Executor
	manager  *manager.ModManager
}

// NewRepository creates a new Repository instance.
func NewRepository(executor manager.Executor, m *manager.ModManager, cfg *Config) *Repository {
	return &Repository{
		Config:   cfg,
		parser:   NewParser(cfg.FS),
		writer:   NewWriter(cfg.FS),
		executor: executor,
		manager:  m,
	}
}

func (r *Repository) List(ctx context.Context) ([]Tool, error) {
	m, err := r.getManifest()
	if err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}

	return m.Tools(), nil
}

func (r *Repository) Add(ctx context.Context, pkgs ...string) error {
	r.Log.Println("add", strings.Join(pkgs, ", "))

	for _, pkg := range pkgs {
		if strings.Contains(pkg, "@") {
			err := r.manager.Add(ctx, pkgs, r.Verbose)
			if err != nil {
				return fmt.Errorf("adding tools: %w", err)
			}
			break
		}
	}

	m, err := r.parser.Parse(r.ManifestPath())
	if err != nil {
		m = NewManifest([]Tool{})
	}

	tools := make([]Tool, len(pkgs))

	for i, pkg := range pkgs {
		pkg = strings.SplitN(pkg, "@", 2)[0]
		t := Tool{
			Path: pkg,
			Flag: ToolFlagRun | ToolFlagBuild,
		}
		m.AddTool(t)
		tools[i] = t
	}

	err = r.writer.Write(r.ManifestPath(), m)
	if err != nil {
		return fmt.Errorf("writing manifest file: %w", err)
	}

	err = r.manager.Sync(ctx, r.Verbose)
	if err != nil {
		return fmt.Errorf("syncing packages: %w", err)
	}

	for _, t := range tools {
		_, err = r.Build(ctx, t)
		if err != nil {
			return fmt.Errorf("building %s: %w", t.Path, err)
		}
	}
	return nil
}

func (r *Repository) Build(ctx context.Context, t Tool) (string, error) {
	binPath := r.BinPath(t.Name())

	if st, err := r.FS.Stat(binPath); err != nil {
		r.Log.Println("build", t)
		err := r.manager.Build(ctx, binPath, t.Path, r.Verbose)
		if err != nil {
			return "", fmt.Errorf("building %s: %w", t.Path, err)
		}
	} else if st.IsDir() {
		return "", fmt.Errorf("%q is a directory", t.Name()) //nolint:err113
	}

	return binPath, nil
}

func (r *Repository) BuildAll(ctx context.Context) error {
	m, err := r.getManifest()
	if err != nil {
		return fmt.Errorf("manifest: %w", err)
	}

	tools := m.Tools()

	var wg sync.WaitGroup
	errs := make([]error, len(tools))

	for i, t := range tools {
		i := i
		t := t
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := r.Build(ctx, t)
			if err != nil {
				errs[i] = err
			}
		}()
	}

	wg.Wait()

	err = errors.Join(errs...)
	if err != nil {
		return fmt.Errorf("building tools: %w", err)
	}

	return nil
}

func (r *Repository) Run(ctx context.Context, name string, args ...string) error {
	m, err := r.getManifest()
	if err != nil {
		return fmt.Errorf("manifest: %w", err)
	}

	t, ok := m.FindTool(name)
	if !ok {
		return fmt.Errorf("failed to find the tool %q", name) //nolint:err113
	}

	bin, err := r.Build(ctx, t)
	if err != nil {
		return fmt.Errorf("building %s: %w", t.Path, err)
	}

	err = r.executor.Exec(ctx, bin, args...)
	if err != nil {
		return fmt.Errorf("executing tool %s: %w", t.Path, err)
	}
	return nil
}

func (r *Repository) getManifest() (*Manifest, error) {
	if err := r.RequireManifest(); err != nil {
		return nil, err
	}

	m, err := r.parser.Parse(r.ManifestPath())
	if err != nil {
		return nil, fmt.Errorf("parsing manifest: %w", err)
	}

	return m, nil
}
