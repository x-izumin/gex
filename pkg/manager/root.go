package manager

import (
	"bytes"
	"errors"
	"path/filepath"

	"github.com/izumin5210/execx"
	pkgErrors "github.com/pkg/errors"
	"github.com/spf13/afero"
)

// FindModRoot infers the root directory of a Go module.
// When there is no module root, it returns an empty string.
func FindModRoot(workDir string, fs afero.Fs, exec *execx.Executor) (string, error) {
	var errs []error

	out, err := exec.Command("go", "env", "GOMOD").CombinedOutput()
	if err != nil {
		errs = append(errs, pkgErrors.Wrap(err, "failed to run `go env GOMOD`"))
	} else if len(bytes.TrimRight(out, "\n")) > 0 {
		return filepath.Dir(string(out)), nil
	}

	dir, err := findDirWithManifest(workDir, fs, "go.mod")
	if err != nil {
		errs = append(errs, pkgErrors.Wrap(err, "failed to find a go.mod file"))
	} else if dir != "" {
		return dir, nil
	}

	return "", errors.Join(errs...)
}

// findDirWithManifest gets a manifest file path.
// When there is no manifest file, it returns an empty string.
func findDirWithManifest(from string, fs afero.Fs, manifest string) (string, error) {
	for {
		if ok, err := afero.Exists(fs, filepath.Join(from, manifest)); err != nil {
			return "", pkgErrors.WithStack(err)
		} else if ok {
			return from, nil
		}

		parent := filepath.Dir(from)
		if parent == from {
			return "", nil
		}
		from = parent
	}
}
