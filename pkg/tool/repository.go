package tool

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/spf13/afero"
	"github.com/x-izumin/gex/internal/toolsgo"
	"github.com/x-izumin/gex/pkg/manager"
)

// Repository is an interface for managing and operating tools
type Repository struct {
	*Config

	executor manager.Executor
	manager  *manager.ModManager
}

// NewRepository creates a new Repository instance.
func NewRepository(executor manager.Executor, m *manager.ModManager, cfg *Config) *Repository {
	return &Repository{
		Config:   cfg,
		executor: executor,
		manager:  m,
	}
}

func (r *Repository) List(ctx context.Context) ([]Tool, error) {
	toolsGo, err := r.readToolsGo(false)
	if err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}

	toolList := make([]Tool, 0, len(toolsGo.Deps))
	for path := range toolsGo.Deps {
		flag := ToolFlagRun
		if _, ok := toolsGo.Builds[path]; ok {
			flag |= ToolFlagBuild
		}
		toolList = append(toolList, Tool{
			Path: path,
			Flag: flag,
		})
	}
	return toolList, nil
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

	toolsGo, err := r.readToolsGo(true)
	if err != nil {
		return fmt.Errorf("reading tools.go: %w", err)
	}

	tools := make([]Tool, len(pkgs))

	for i, pkg := range pkgs {
		pkg = strings.SplitN(pkg, "@", 2)[0]
		toolsGo.Deps[pkg] = struct{}{}
		toolsGo.Builds[pkg] = struct{}{}

		t := Tool{
			Path: pkg,
			Flag: ToolFlagRun | ToolFlagBuild,
		}
		tools[i] = t
	}

	err = r.writeToolsGo(toolsGo)
	if err != nil {
		return fmt.Errorf("writing tools.go: %w", err)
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
	tools, err := r.List(ctx)
	if err != nil {
		return fmt.Errorf("listing dependencies to build: %w", err)
	}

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
	tools, err := r.List(ctx)
	if err != nil {
		return fmt.Errorf("listing tools: %w", err)
	}

	t, err := findTool(tools, name)
	if err != nil {
		return fmt.Errorf("failed to find the tool %q: %w", name, err)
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

func (r *Repository) RegenerateToolsGo(ctx context.Context) error {
	path := filepath.Join(r.RootDir, r.ManifestName)
	m, err := NewParser(r.FS).Parse(path)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", path, err)
	}
	err = NewWriter(r.FS).Write(path, m)
	if err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

func (r *Repository) readToolsGo(allowMissing bool) (toolsgo.ToolsGo, error) {
	toolsGoSrc, err := afero.ReadFile(r.FS, r.ManifestPath())
	if allowMissing && errors.Is(err, afero.ErrFileNotFound) {
		return toolsgo.ToolsGo{Deps: map[string]struct{}{}, Builds: map[string]struct{}{}}, nil
	} else if err != nil {
		return toolsgo.ToolsGo{}, fmt.Errorf("reading tools.go: %w", err)
	}

	toolsGo, err := toolsgo.ParseToolsGo(string(toolsGoSrc))
	if err != nil {
		return toolsgo.ToolsGo{}, fmt.Errorf("parsing tools.go: %w", err)
	}

	return toolsGo, nil
}

func (r *Repository) writeToolsGo(toolsGo toolsgo.ToolsGo) error {
	toolsGoSrc := toolsGo.Generate()

	err := afero.WriteFile(r.FS, r.ManifestPath(), []byte(toolsGoSrc), 0o644)
	if err != nil {
		return fmt.Errorf("writing tools.go: %w", err)
	}
	return nil
}

func findTool(tools []Tool, shortName string) (Tool, error) {
	count := 0
	var found Tool
	for _, t := range tools {
		if t.Name() == shortName {
			count++
			found = t
		}
	}

	if count == 0 {
		return Tool{}, fmt.Errorf("tool %q not found", shortName) //nolint:err113
	} else if count > 1 {
		return Tool{}, fmt.Errorf("ambiguous tool %q", shortName) //nolint:err113
	}

	return found, nil
}
