package tool

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/x-izumin/gex/internal/manifestset"
	"github.com/x-izumin/gex/internal/modutil"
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
	s, err := manifestset.ReadManifestSet(r.FS, r.BaseDir())
	if err != nil {
		return nil, fmt.Errorf("reading manifests: %w", err)
	}

	var tools []Tool
	for path, entry := range s.ToolMap {
		var flag ToolFlag
		if entry.GoModIndex > 0 {
			flag |= ToolFlagTool
		}
		if entry.ToolsGoIndex > 0 {
			flag |= ToolFlagRun
			if entry.Builds {
				flag |= ToolFlagBuild
			}
		}
		tools = append(tools, Tool{
			Path: path,
			Flag: flag,
		})
	}
	slices.SortFunc(tools, func(a, b Tool) int {
		aEntry := s.ToolMap[a.Path]
		bEntry := s.ToolMap[b.Path]

		c := cmp.Compare(aEntry.GoModIndex, bEntry.GoModIndex)
		if c != 0 {
			return c
		}
		c = cmp.Compare(aEntry.ToolsGoIndex, bEntry.ToolsGoIndex)
		if c != 0 {
			return c
		}
		if aEntry.Builds && !bEntry.Builds {
			return -1
		} else if !aEntry.Builds && bEntry.Builds {
			return 1
		}
		return cmp.Compare(a.Path, b.Path)
	})
	return tools, nil
}

// Add adds new tools to the repository.
// The packages may include version suffixes `@version`. In this case, it internally calls `go mod` to add the specific version.
func (r *Repository) Add(ctx context.Context, pkgs ...string) error {
	r.Log.Println("add", strings.Join(pkgs, ", "))

	for _, pkg := range pkgs {
		if strings.Contains(pkg, "@") {
			err := r.manager.Add(ctx, pkgs, r.Verbose)
			if err != nil {
				return fmt.Errorf("adding tool %s: %w", pkg, err)
			}
			break
		}
	}

	s, err := manifestset.ReadManifestSet(r.FS, r.BaseDir())
	if err != nil {
		return fmt.Errorf("reading manifests: %w", err)
	}

	for _, versionedPkg := range pkgs {
		pkg, _, _ := strings.Cut(versionedPkg, "@")
		toolData := s.ToolMap[pkg]
		if toolData.ToolsGoIndex == 0 {
			toolData.ToolsGoIndex = s.FreshToolsGoIndex()
		}
		toolData.Builds = true
		s.ToolMap[pkg] = toolData
	}

	err = s.Write(r.FS, r.BaseDir())
	if err != nil {
		return fmt.Errorf("writing manifests back: %w", err)
	}

	err = r.manager.Sync(ctx, r.Verbose)
	if err != nil {
		return fmt.Errorf("syncing packages: %w", err)
	}

	for _, versionedPkg := range pkgs {
		pkg, _, _ := strings.Cut(versionedPkg, "@")
		_, err = r.Build(ctx, pkg)
		if err != nil {
			return fmt.Errorf("building %s: %w", pkg, err)
		}
	}
	return nil
}

func (r *Repository) Build(ctx context.Context, toolPath string) (string, error) {
	toolName := modutil.ShortName(toolPath)
	binPath := r.BinPath(toolName)

	st, err := r.FS.Stat(binPath)
	if os.IsNotExist(err) { //nolint:gocritic
		r.Log.Println("build", toolName)
		err := r.manager.Build(ctx, binPath, toolPath, r.Verbose)
		if err != nil {
			return "", fmt.Errorf("building %s: %w", toolPath, err)
		}
	} else if err != nil {
		return "", fmt.Errorf("stat %q: %w", binPath, err)
	} else if st.IsDir() {
		return "", fmt.Errorf("%q is a directory", binPath) //nolint:err113
	}

	return binPath, nil
}

func (r *Repository) BuildAll(ctx context.Context) error {
	tools, err := r.List(ctx)
	if err != nil {
		return fmt.Errorf("listing tools: %w", err)
	}

	var wg sync.WaitGroup
	errs := make([]error, len(tools))

	for i, tool := range tools {
		i := i
		tool := tool

		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := r.Build(ctx, tool.Path)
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

	tools = slices.DeleteFunc(tools, func(t Tool) bool {
		return modutil.ShortName(t.Path) != name
	})

	if len(tools) == 0 {
		return fmt.Errorf("tool %q not found", name) //nolint:err113
	} else if len(tools) > 1 {
		return fmt.Errorf("ambiguous tool %q: %v", name, tools) //nolint:err113
	}

	tool := tools[0]

	if tool.Flag&ToolFlagTool != 0 {
		// Eligible for `go tool`
		err := r.executor.Exec(ctx, "go", append([]string{"tool", name}, args...)...)
		if err != nil {
			return fmt.Errorf("executing go tool %s: %w", name, err)
		}
		return nil
	} else {
		// It must have ToolFlagRun set (meaning it is eligible for `go run`)
		// It might also be eligible for `./bin/<tool>` (if ToolFlagBin is set), but we no longer need to do that.
		err := r.executor.Exec(ctx, "go", append([]string{"run", tool.Path}, args...)...)
		if err != nil {
			return fmt.Errorf("executing go run %s: %w", tool.Path, err)
		}
		return nil
	}
}

func (r *Repository) RegenerateManifests(ctx context.Context) error {
	s, err := manifestset.ReadManifestSet(r.FS, r.BaseDir())
	if err != nil {
		return fmt.Errorf("reading manifest set: %w", err)
	}

	err = s.Write(r.FS, r.BaseDir())
	if err != nil {
		return fmt.Errorf("writing manifest set: %w", err)
	}
	return nil
}
