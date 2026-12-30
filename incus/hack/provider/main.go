package main

import "github.com/devsy-org/providers/lib/spec"

const (
	providerName = "incus"
	cpuOption    = "INCUS_CPUS"
	memoryOption = "INCUS_MEMORY_GIB"
)

func main() {
	spec.Main(providerName, define)
}

func size(cpus, memory string) spec.MachineProfile {
	return spec.MachineProfile{
		Description: cpus + " CPUs, " + memory + " GiB memory",
		Options:     map[string]string{cpuOption: cpus, memoryOption: memory},
	}
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description: "Run Docker workspaces in local Incus system containers or virtual machines.",
		MachineProfiles: map[string]spec.MachineProfile{
			"small":  size("2", "4"),
			"medium": size("4", "8"),
			"large":  size("8", "16"),
		},
		Options: spec.Options{
			cpuOption: {Description: "CPU count. Leave empty to inherit the Incus profile."},
			memoryOption: {
				Description: "Memory in whole GiB. Leave empty to inherit the Incus profile.",
			},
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
