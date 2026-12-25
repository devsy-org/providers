package main

import (
	"github.com/devsy-org/providers/lib/spec"
)

const (
	providerName = "dockerless"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Icon: "https://raw.githubusercontent.com/devsy-org/devsy/main/" +
			"desktop/src/renderer/public/icons/providers/docker.svg",
		Home:        "https://github.com/devsy-org/devsy",
		Description: "Devsy without Docker",
		Options:     buildOptions(),
		Agent:       buildAgent(r),
		Exec: map[string]string{
			"command": "\"${DEVSY}\" helper sh -c \"${COMMAND}\"",
		},
	}
}

func buildOptions() spec.Options {
	return spec.Options{
		"TARGET_DIR": {
			Description: "Root directory for the container and images.",
			Required:    true,
		},
	}
}

func buildAgent(r *spec.Release) spec.Agent {
	return spec.Agent{
		ContainerInactivityTimeout: "${INACTIVITY_TIMEOUT}",
		Local:                      true,
		Docker: &spec.Docker{
			Install: false,
		},
		Binaries: spec.Binaries{"DOCKERLESS_PROVIDER": r.Binaries(spec.Linux())},
		Driver:   "custom",
		Custom: &spec.CustomDriver{
			FindDevContainer:    "\"${DOCKERLESS_PROVIDER}\" find",
			CommandDevContainer: "\"${DOCKERLESS_PROVIDER}\" command",
			StartDevContainer:   "\"${DOCKERLESS_PROVIDER}\" start",
			StopDevContainer:    "\"${DOCKERLESS_PROVIDER}\" stop",
			RunDevContainer:     "\"${DOCKERLESS_PROVIDER}\" run",
			DeleteDevContainer:  "\"${DOCKERLESS_PROVIDER}\" delete",
			TargetArchitecture:  "\"${DOCKERLESS_PROVIDER}\" target-architecture",
		},
	}
}
