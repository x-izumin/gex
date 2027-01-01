package modutil_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/x-izumin/gex/internal/modutil"
)

func Test_IsVersionElement(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{name: "v0", s: "v0", want: false},
		{name: "v1", s: "v1", want: false},
		{name: "v2", s: "v2", want: true},
		{name: "v9", s: "v9", want: true},
		{name: "v1... except v1", s: "v15", want: true},
		{name: "not prefixed by v", s: "325", want: false},
		{name: "prefixed by V", s: "V2", want: false},
		{name: "not a number", s: "v2a", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := modutil.IsVersionElement(tt.s)
			if diff := cmp.Diff(got, tt.want); diff != "" {
				t.Errorf("IsVersionElement() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func Test_ShortName(t *testing.T) {
	tests := []struct {
		name       string
		importPath string
		want       string
	}{
		{name: "no version", importPath: "git.example.com/foo/bar", want: "bar"},
		{name: "v2 version", importPath: "git.example.com/foo/bar/v2", want: "bar"},
		{name: "single element", importPath: "bar", want: "bar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := modutil.ShortName(tt.importPath)
			if diff := cmp.Diff(got, tt.want); diff != "" {
				t.Errorf("ShortName() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
