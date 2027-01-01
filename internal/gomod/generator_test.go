package gomod_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/x-izumin/gex/internal/gomod"
)

func TestGoModParseAndGenerate(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantTools []string
		setTools  []string
		wantSrc   string
	}{
		{
			name: "unchanged",
			src: `module github.com/x-izumin/gex

require (
	golang.org/x/tools v0.1.0
)

tool (
	// Comment
	golang.org/x/lint/golint // foo bar
)
`,
			wantTools: []string{
				"golang.org/x/lint/golint",
			},
			setTools: []string{
				"golang.org/x/lint/golint",
			},
			wantSrc: `module github.com/x-izumin/gex

require (
	golang.org/x/tools v0.1.0
)

tool (
	// Comment
	golang.org/x/lint/golint // foo bar
)
`,
		},

		{
			name: "changed (multiple tools)",
			src: `module github.com/x-izumin/gex

require (
	golang.org/x/tools v0.1.0
)

tool (
	// Comment
	golang.org/x/lint/golint // foo bar
)
`,
			wantTools: []string{
				"golang.org/x/lint/golint",
			},
			setTools: []string{
				"golang.org/x/lint/golint",
				"github.com/aarondl/sqlboiler/v4",
			},
			wantSrc: `module github.com/x-izumin/gex

require (
	golang.org/x/tools v0.1.0
)

tool (
	golang.org/x/lint/golint
	github.com/aarondl/sqlboiler/v4
)
`,
		},

		{
			name: "changed (single tool)",
			src: `module github.com/x-izumin/gex

require (
	golang.org/x/tools v0.1.0
)

tool (
	// Comment
	golang.org/x/lint/golint // foo bar
)
`,
			wantTools: []string{
				"golang.org/x/lint/golint",
			},
			setTools: []string{
				"github.com/aarondl/sqlboiler/v4",
			},
			wantSrc: `module github.com/x-izumin/gex

require (
	golang.org/x/tools v0.1.0
)

tool github.com/aarondl/sqlboiler/v4
`,
		},

		{
			name: "changed (no tool)",
			src: `module github.com/x-izumin/gex

require (
	golang.org/x/tools v0.1.0
)

tool (
	// Comment
	golang.org/x/lint/golint // foo bar
)
`,
			wantTools: []string{
				"golang.org/x/lint/golint",
			},
			setTools: []string{},
			wantSrc: `module github.com/x-izumin/gex

require (
	golang.org/x/tools v0.1.0
)

`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gm, err := gomod.ParseGoMod(tt.src)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if diff := cmp.Diff(tt.wantTools, gm.Tools()); diff != "" {
				t.Errorf("Tools() mismatch (-want +got):\n%s", diff)
			}

			gm.SetTools(tt.setTools)
			gotSrc := gm.Generate()
			if diff := cmp.Diff(tt.wantSrc, gotSrc); diff != "" {
				t.Errorf("Generate() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
