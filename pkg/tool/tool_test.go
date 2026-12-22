package tool_test

import (
	"testing"

	"github.com/x-izumin/gex/pkg/tool"
)

func Test_Tool_Name(t *testing.T) {
	tests := []struct {
		name string
		t    tool.Tool
		want string
	}{
		{name: "no version", t: "github.com/foo/bar", want: "bar"},
		{name: "v2", t: "github.com/foo/bar/v2", want: "bar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.t.Name()
			if got != tt.want {
				t.Errorf("Tool.Name() = %v, want %v", got, tt.want)
			}
		})
	}
}
