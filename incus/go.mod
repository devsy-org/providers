module github.com/devsy-org/providers/incus

go 1.27.5

require (
	github.com/devsy-org/devsy v1.36.0
	github.com/devsy-org/providers/lib/cli v0.0.0
	github.com/devsy-org/providers/lib/machine v0.0.0
	github.com/devsy-org/providers/lib/spec v0.0.0
	github.com/spf13/cobra v1.10.2
)

require (
	al.essio.dev/pkg/shellescape v1.6.1 // indirect
	github.com/AlecAivazis/survey/v2 v2.3.7 // indirect
	github.com/devsy-org/devsy/logging v0.0.0-20261224063040-3a33b7c78ab6 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/zapr v1.3.0 // indirect
	github.com/goccy/go-yaml v1.19.2 // indirect
	github.com/gofrs/flock v0.13.1 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/kballard/go-shellquote v0.0.0-20180428030007-95032a82bc51 // indirect
	github.com/mattn/go-colorable v0.1.15 // indirect
	github.com/mattn/go-isatty v0.0.23 // indirect
	github.com/mgutz/ansi v0.0.0-20200706080929-d51e80ef957d // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.28.0 // indirect
	go.yaml.in/yaml/v2 v2.4.4 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/term v0.47.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	sigs.k8s.io/yaml v1.6.0 // indirect
)

replace github.com/devsy-org/providers/lib/cli => ../lib/cli

replace github.com/devsy-org/providers/lib/machine => ../lib/machine

replace github.com/devsy-org/providers/lib/spec => ../lib/spec
