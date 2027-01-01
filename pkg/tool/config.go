package tool

import (
	"log"
	"path/filepath"

	"github.com/spf13/afero"
)

// Config contains configurations to manage development tools.
type Config struct {
	FS           afero.Fs
	WorkingDir   string
	RootDir      string
	ManifestName string
	BinDirName   string
	Verbose      bool
	Log          *log.Logger
}

func (c *Config) GoModPath() string {
	return filepath.Join(c.BaseDir(), "go.mod")
}

func (c *Config) ManifestPath() string {
	return filepath.Join(c.BaseDir(), c.ManifestName)
}

func (c *Config) BinDir() string {
	return filepath.Join(c.BaseDir(), c.BinDirName)
}

func (c *Config) BinPath(bin string) string {
	return filepath.Join(c.BinDir(), bin)
}

func (c *Config) BaseDir() (dir string) {
	dir = c.RootDir
	if dir == "" {
		dir = c.WorkingDir
	}
	return
}
