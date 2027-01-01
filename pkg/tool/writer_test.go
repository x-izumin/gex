package tool_test

import (
	"testing"

	"github.com/bradleyjkemp/cupaloy/v2"
	"github.com/spf13/afero"
	"github.com/x-izumin/gex/pkg/tool"
)

func TestWriter_Write(t *testing.T) {
	fs := afero.NewMemMapFs()
	writer := tool.NewWriter(fs)

	in := tool.NewManifest([]tool.Tool{
		{Path: "github.com/gogo/protobuf/protoc-gen-gogofast", Flag: tool.ToolFlagRun | tool.ToolFlagBuild},
		{Path: "github.com/grpc-ecosystem/grpc-gateway/protoc-gen-grpc-gateway", Flag: tool.ToolFlagRun | tool.ToolFlagBuild},
		{Path: "github.com/grpc-ecosystem/grpc-gateway/protoc-gen-swagger", Flag: tool.ToolFlagRun | tool.ToolFlagBuild},
		{Path: "github.com/volatiletech/sqlboiler", Flag: tool.ToolFlagRun | tool.ToolFlagBuild},
		{Path: "github.com/volatiletech/sqlboiler/drivers/sqlboiler-psql", Flag: tool.ToolFlagRun | tool.ToolFlagBuild},
	})
	path := "/home/src/awesomeapp/tools"

	err := writer.Write(path, in)
	if err != nil {
		t.Fatalf("Write() returned an error: %v", err)
	}

	data, err := afero.ReadFile(fs, path)
	if err != nil {
		t.Fatalf("faield to read %s: %v", path, err)
	}

	t.Run("tools.go", func(t *testing.T) {
		cupaloy.SnapshotT(t, string(data))
	})
}
