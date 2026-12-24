package gex

import (
	"fmt"
	"io"
	"log"
	"os"

	"github.com/izumin5210/execx"
	"github.com/spf13/afero"
	"github.com/x-izumin/gex/pkg/manager"
	"github.com/x-izumin/gex/pkg/tool"
)

// Config specifies the configuration for managing development tools.
type Config struct {
	OutWriter io.Writer
	ErrWriter io.Writer
	InReader  io.Reader

	FS   afero.Fs
	Exec *execx.Executor

	WorkingDir   string
	RootDir      string
	ManifestName string
	BinDirName   string

	Verbose bool
	Logger  *log.Logger
}

func CreateDefaultConfig() (*Config, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("querying cwd: %w", err)
	}
	if wd == "" {
		wd = "."
	}
	cfg := &Config{
		OutWriter:    os.Stdout,
		ErrWriter:    os.Stderr,
		InReader:     os.Stdin,
		FS:           afero.NewOsFs(),
		Exec:         execx.New(),
		WorkingDir:   wd,
		ManifestName: "tools.go",
		BinDirName:   "bin",
		Logger:       log.New(io.Discard, "", 0),
	}
	return cfg, nil
}

// Create creates a new instance of tool.Repository to manage development tools.
func (c *Config) Create() (*tool.Repository, error) {
	err := c.setDefaultsIfNeeded()
	if err != nil {
		return nil, fmt.Errorf("tool repo defaults: %w", err)
	}

	executor := manager.NewExecutor(c.Exec, c.OutWriter, c.ErrWriter, c.InReader, c.WorkingDir, c.Logger)
	m := manager.NewModManager(executor)

	return tool.NewRepository(executor, m, &tool.Config{
		FS:           c.FS,
		WorkingDir:   c.WorkingDir,
		RootDir:      c.RootDir,
		ManifestName: c.ManifestName,
		BinDirName:   c.BinDirName,
		Verbose:      c.Verbose,
		Log:          c.Logger,
	}), nil
}

func (c *Config) InferRoot() error {
	if c.RootDir != "" {
		return nil
	}
	rootDir, err := manager.FindModRoot(c.WorkingDir, c.FS, c.Exec)
	if err != nil {
		return fmt.Errorf("module root inference: %w", err)
	}
	if rootDir != "" {
		c.RootDir = rootDir
	} else {
		// If no module root is found, default to the working directory
		c.RootDir = c.WorkingDir
	}
	return nil
}

func (c *Config) setDefaultsIfNeeded() error {
	d, err := CreateDefaultConfig()
	if err != nil {
		return fmt.Errorf("obtaining defaults: %w", err)
	}

	if c.OutWriter == nil {
		c.OutWriter = d.OutWriter
	}
	if c.ErrWriter == nil {
		c.ErrWriter = d.ErrWriter
	}
	if c.InReader == nil {
		c.InReader = d.InReader
	}
	if c.FS == nil {
		c.FS = d.FS
	}
	if c.Exec == nil {
		c.Exec = d.Exec
	}
	if c.WorkingDir == "" {
		c.WorkingDir = d.WorkingDir
	}
	if c.ManifestName == "" {
		c.ManifestName = d.ManifestName
	}
	if c.BinDirName == "" {
		c.BinDirName = d.BinDirName
	}
	if c.Logger == nil {
		c.Logger = d.Logger
	}
	err = c.InferRoot()
	if err != nil {
		return fmt.Errorf("inferring module root: %w", err)
	}
	return nil
}
