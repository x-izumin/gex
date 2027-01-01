package gomod_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/x-izumin/gex/internal/gomod"
)

func TestParseGoMod(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "multiple tools",
			src: `module github.com/x-izumin/gex

go 1.21

require (
	github.com/golang/mock v1.6.0 // indirect
	github.com/google/go-cmp v0.5.9 // indirect
	github.com/volatiletech/sqlboiler/v4 v4.11.0 // indirect
)

tool (
	github.com/golang/mock/mockgen
	golang.org/x/lint/golint
)
			`,
			want: []string{
				"github.com/golang/mock/mockgen",
				"golang.org/x/lint/golint",
			},
		},

		{
			name: "no tools",
			src: `module github.com/x-izumin/gex

go 1.21

require (
	github.com/golang/mock v1.6.0 // indirect
	github.com/google/go-cmp v0.5.9 // indirect
	github.com/volatiletech/sqlboiler/v4 v4.11.0 // indirect
)
			`,
			want: nil,
		},

		{
			name: "single tool",
			src: `module github.com/x-izumin/gex

go 1.21

require (
	github.com/golang/mock v1.6.0 // indirect
	github.com/google/go-cmp v0.5.9 // indirect
	github.com/volatiletech/sqlboiler/v4 v4.11.0 // indirect
)

tool github.com/golang/mock/mockgen
			`,
			want: []string{
				"github.com/golang/mock/mockgen",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := gomod.ParseGoMod(tt.src)
			if err != nil {
				t.Fatalf("ParseGoMod() returned an error: %v", err)
			}
			if diff := cmp.Diff(got.Tools(), tt.want); diff != "" {
				t.Errorf("ParseGoMod() differs: (-want +got)\n%s", diff)
			}
		})
	}
}
