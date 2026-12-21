module github.com/x-izumin/gex

go 1.16

require (
	github.com/bradleyjkemp/cupaloy/v2 v2.5.0
	github.com/google/go-cmp v0.4.0
	github.com/izumin5210/execx v0.1.0
	github.com/pkg/errors v0.9.1
	github.com/spf13/afero v1.2.2
	github.com/spf13/pflag v1.0.5
)

retract (
	// `gex --version` reports 0.6.1.
	v0.7.0
	// These versions declare the module path github.com/izumin5210/gex.
	// Use github.com/izumin5210/gex@v0.6.2 for the old module path.
	[v0.1.0, v0.6.2]
)
