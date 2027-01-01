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
		{name: "no version", t: tool.Tool{Path: "github.com/foo/bar", Flag: tool.ToolFlagRun | tool.ToolFlagBuild}, want: "bar"},
		{name: "v2", t: tool.Tool{Path: "github.com/foo/bar/v2", Flag: tool.ToolFlagRun | tool.ToolFlagBuild}, want: "bar"},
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
