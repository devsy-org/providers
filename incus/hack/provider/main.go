package main

import "github.com/devsy-org/providers/lib/spec"

const providerName = "incus"

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description: "Run Docker workspaces in local Incus system containers or virtual machines.",
		Options: spec.Options{
			"INCUS_IMAGE": {
				Description: "Linux image alias or fingerprint to launch.",
				Default:     "images:ubuntu/24.04",
			},
			"INCUS_PROJECT": {
				Description: "Existing project on the local Incus server.",
				Default:     "default",
			},
			"INCUS_PROFILE": {
				Description: "Existing profile with a root disk and network for the guest.",
				Default:     "default",
			},
			"INCUS_TYPE": {
				Description: "Use a nested unprivileged system container or a virtual machine.",
				Default:     "container",
				Enum:        []string{"container", "vm"},
			},
			"INACTIVITY_TIMEOUT": {
				Description: "Stop the machine after it has been idle this long.",
				Default:     "10m",
			},
		},
		Agent: spec.Agent{
			InactivityTimeout: "${INACTIVITY_TIMEOUT}",
			Driver:            "docker",
			Exec:              map[string]string{"shutdown": "systemctl poweroff"},
		},
		Binaries: spec.Binaries{"INCUS_PROVIDER": r.Binaries(spec.Linux())},
		Exec: map[string]string{
			"init":    "${INCUS_PROVIDER} init",
			"command": "${INCUS_PROVIDER} command",
			"create":  "${INCUS_PROVIDER} create",
			"delete":  "${INCUS_PROVIDER} delete",
			"start":   "${INCUS_PROVIDER} start",
			"stop":    "${INCUS_PROVIDER} stop",
			"status":  "${INCUS_PROVIDER} status",
		},
	}
}
