package tool

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func Test_isVersionElement(t *testing.T) {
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
			got := isVersionElement(tt.s)
			if diff := cmp.Diff(got, tt.want); diff != "" {
				t.Errorf("isVersionElement() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
