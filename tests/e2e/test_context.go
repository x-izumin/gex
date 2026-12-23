package main

import (
	"io"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/bradleyjkemp/cupaloy/v2"
	"golang.org/x/tools/go/packages/packagestest"
)

func CreateTestContext(t *testing.T, debug bool) *TestContext {
	t.Helper()
	tc := &TestContext{debug: debug}
	tc.setupSandbox(t)
	return tc
}

type TestContext struct {
	exported *packagestest.Exported
	debug    bool
	closers  []func(t *testing.T)
}

func (tc *TestContext) setupSandbox(t *testing.T) {
	t.Helper()

	tc.exported = packagestest.Export(t, packagestest.Modules, []packagestest.Module{
		{Name: "sampleapp", Files: map[string]interface{}{".keep": "", "main.go": "package main"}},
	})
	tc.closers = append(tc.closers, func(t *testing.T) {
		if tc.debug {
			t.Log("Keep the test environment on debug mode")
			return
		}
		tc.exported.Cleanup()
	})

	t.Logf("root directory: %s", tc.rootDir())
}

func (tc *TestContext) Close(t *testing.T) {
	for i := len(tc.closers) - 1; i >= 0; i-- {
		tc.closers[i](t)
	}
}

func (tc *TestContext) rootDir() string {
	return tc.exported.Config.Dir
}

func (tc *TestContext) binDir() string {
	return filepath.Join(tc.rootDir(), "bin")
}

func (tc *TestContext) environ() []string {
	env := make([]string, 0, len(tc.exported.Config.Env))
	for _, kv := range tc.exported.Config.Env {
		if strings.HasPrefix(kv, "GOPROXY=") {
			continue
		}
		env = append(env, kv)
	}
	return env
}

func (tc *TestContext) SnapshotManifest(t *testing.T) {
	t.Helper()
	t.Run("tools.go", func(t *testing.T) {
		data, err := ioutil.ReadFile(filepath.Join(tc.rootDir(), "tools.go"))
		tc.checkErr(t, err)
		cupaloy.SnapshotT(t, string(data))
	})
}

func (tc *TestContext) CheckBinaries(t *testing.T, wantBins []string) {
	files, err := ioutil.ReadDir(tc.binDir())
	tc.checkErr(t, err)
	var gotBins []string
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		gotBins = append(gotBins, f.Name())
	}
	sort.Strings(gotBins)
	sort.Strings(wantBins)
	if got, want := gotBins, wantBins; !reflect.DeepEqual(got, want) {
		t.Errorf("generated bins list is %v, want %v", got, want)
	}
}

func (tc *TestContext) RemoveBinaries(t *testing.T) {
	tc.checkErr(t, os.RemoveAll(tc.binDir()))
}

func (tc *TestContext) Bin(name string) string {
	return filepath.Join(tc.binDir(), name)
}

func (tc *TestContext) ExecCmd(t *testing.T, name string, args ...string) {
	tc.ExecCmdWithOut(t, name, args, NewTestWriter(t), NewTestWriter(t))
}

func (tc *TestContext) ExecCmdWithOut(t *testing.T, name string, args []string, outW, errW io.Writer) {
	cmd := exec.Command(name, args...)
	cmd.Dir = tc.rootDir()
	cmd.Env = tc.environ()
	cmd.Stdout = outW
	cmd.Stderr = errW
	tc.checkErr(t, cmd.Run())
}

func (tc *TestContext) checkErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
