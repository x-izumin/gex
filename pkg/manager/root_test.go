package manager_test

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/izumin5210/execx"
	"github.com/spf13/afero"
	"github.com/x-izumin/gex/pkg/manager"
)

func TestFindModRoot(t *testing.T) {
	wd := "/go/src/awesomeapp/foobar"

	t.Setenv("GO111MODULE", "")

	checkGoEnvCmd := func(t *testing.T, args []string) {
		t.Helper()
		if diff := cmp.Diff(args, []string{"go", "env", "GOMOD"}); diff != "" {
			t.Errorf("args differs: (-want +got)\n%s", diff)
		}
	}
	createExec := func(t *testing.T, out string) *execx.Executor {
		t.Helper()
		return execx.New(
			execx.WithFakeProcess(func(_ context.Context, cmd *exec.Cmd) error {
				checkGoEnvCmd(t, cmd.Args)
				fmt.Fprintln(cmd.Stdout, out+"\n")
				return nil
			}),
		)
	}
	dieIf := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("should not be error, got %v", err)
		}
	}
	createFS := func(t *testing.T) afero.Fs {
		t.Helper()
		fs := afero.NewMemMapFs()
		dieIf(t, fs.MkdirAll(wd, 0o755))
		return fs
	}

	cases := []struct {
		test    string
		fs      afero.Fs
		execer  *execx.Executor
		root    string
		wantErr bool
	}{
		{
			test:   "modules",
			fs:     createFS(t),
			execer: createExec(t, filepath.Join(wd, "go.mod")),
			root:   wd,
		},
		{
			test:   "modules from subdirectory",
			fs:     createFS(t),
			execer: createExec(t, filepath.Join(filepath.Dir(wd), "go.mod")),
			root:   filepath.Dir(wd),
		},
		{
			test: "dep - no longer detected",
			fs: func() afero.Fs {
				fs := createFS(t)
				path := filepath.Join(wd, "Gopkg.toml")
				dieIf(t, afero.WriteFile(fs, path, []byte(""), 0o644))
				return fs
			}(),
			execer: createExec(t, ""),
			root:   "",
		},
		{
			test: "dep from subdirectory - no longer detected",
			fs: func() afero.Fs {
				fs := createFS(t)
				path := filepath.Join(filepath.Dir(wd), "Gopkg.toml")
				dieIf(t, afero.WriteFile(fs, path, []byte(""), 0o644))
				return fs
			}(),
			execer: createExec(t, ""),
			root:   "",
		},
		{
			test:   "unknown",
			fs:     createFS(t),
			execer: createExec(t, ""),
			root:   "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.test, func(t *testing.T) {
			root, err := manager.FindModRoot(wd, tc.fs, tc.execer)

			if tc.wantErr {
				if err == nil {
					t.Errorf("should be error, but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("should not be error, got %v", err)
			}

			if got, want := root, tc.root; got != want {
				t.Errorf("Detected root is %s, want %s", got, want)
			}
		})
	}
}
