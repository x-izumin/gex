package manager

import (
	"bytes"
	"path/filepath"

	"github.com/izumin5210/execx"
	"github.com/pkg/errors"
	"github.com/spf13/afero"
)

// Type represents the dependencies management tool that is used.
//
// Deprecated: we always use Go Modules to manage dependencies, so this type is unnecessary.
type Type int

// Type values
const (
	TypeUnknown Type = iota

	// TypeModules represents the "go mod" dependency management tool.
	TypeModules

	// TypeDep represents the "dep" dependency management tool.
	//
	// Deprecated: dep is no longer supported.
	TypeDep
)

func (t Type) Vendor() bool { return false }

func (t Type) String() string {
	switch t {
	case TypeModules:
		return "mod"
	case TypeDep:
		return "dep"
	case TypeUnknown:
		fallthrough
	default:
		return "unknown"
	}
}

// DetectType detects a current Mode and sets a root directory.
func DetectType(workDir string, fs afero.Fs, exec *execx.Executor) (t Type, rootDir string) {
	dir, ok := lookupMod(workDir, fs, exec)
	if ok {
		return TypeModules, dir
	}

	return TypeModules, workDir
}

// FindRoot gets a manifest file path.
func FindRoot(from string, fs afero.Fs, manifest string) (string, error) {
	for {
		if ok, err := afero.Exists(fs, filepath.Join(from, manifest)); ok {
			return from, nil
		} else if err != nil {
			return "", errors.WithStack(err)
		}

		parent := filepath.Dir(from)
		if parent == from {
			return "", errors.New("could not find manifest")
		}
		from = parent
	}
}

func lookupMod(workDir string, fs afero.Fs, exec *execx.Executor) (string, bool) {
	out, err := exec.Command("go", "env", "GOMOD").CombinedOutput()
	if err == nil && len(bytes.TrimRight(out, "\n")) > 0 {
		return filepath.Dir(string(out)), true
	}

	dir, err := FindRoot(workDir, fs, "go.mod")
	if err == nil {
		return dir, true
	}

	return "", false
}
