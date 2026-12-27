// Command provider generates provider.yaml for a given version, resolving binary
// download URLs and checksums from ./dist/checksums.txt.
//
// Usage: go run ./hack/provider/main.go <version> > ./dist/provider.yaml
package main

import (
	"github.com/devsy-org/providers/lib/spec"
)

const (
	providerName = "orbstack"
	valueTrue    = "true"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description:  "Devsy on OrbStack machines.",
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(),
		Binaries:     spec.Binaries{"ORBSTACK_PROVIDER": r.Binaries(spec.Darwin())},
		Exec: map[string]string{
			"init":    "${ORBSTACK_PROVIDER} init",
			"command": "${ORBSTACK_PROVIDER} command",
			"create":  "${ORBSTACK_PROVIDER} create",
			"delete":  "${ORBSTACK_PROVIDER} delete",
			"start":   "${ORBSTACK_PROVIDER} start",
			"stop":    "${ORBSTACK_PROVIDER} stop",
			"status":  "${ORBSTACK_PROVIDER} status",
		},
	}
}

func buildOptionGroups() []spec.OptionGroup {
	return []spec.OptionGroup{
		{
			Name:           "Machine options",
			DefaultVisible: true,
			Options: []string{
				"ORBSTACK_DISTRO", "ORBSTACK_VERSION", "ORBSTACK_ARCH",
				"ORBSTACK_CPUS", "ORBSTACK_MEMORY", "ORBSTACK_DISK", "ORBSTACK_ISOLATED",
			},
		},
		{
			Name:           "Agent options",
			DefaultVisible: false,
			Options: []string{
				"ORBSTACK_PATH", "AGENT_PATH", "INACTIVITY_TIMEOUT",
				"INJECT_DOCKER_CREDENTIALS", "INJECT_GIT_CREDENTIALS",
			},
		},
	}
}

func buildOptions() spec.Options {
	return spec.Options{
		"ORBSTACK_DISTRO": {
			Description: "Linux distribution for the machine.",
			Default:     "ubuntu",
			Suggestions: []string{"ubuntu", "debian", "fedora", "alma", "centos", "alpine", "arch"},
		},
		"ORBSTACK_VERSION": {Description: "Distro version (e.g. 24.04). Empty uses the latest."},
		"ORBSTACK_ARCH": {
			Description: "CPU architecture. Empty uses the host architecture.",
			Suggestions: []string{"arm64", "amd64"},
		},
		"ORBSTACK_CPUS": {
			Description: "CPU core limit for the machine. Empty uses the OrbStack default.",
		},
		"ORBSTACK_MEMORY": {
			Description: "Memory limit for the machine, e.g. 4G. Empty uses the OrbStack default.",
		},
		"ORBSTACK_DISK": {
			Description: "Disk limit for the machine, e.g. 64G. Empty uses the OrbStack default.",
		},
		"ORBSTACK_ISOLATED": {
			Description: "Create an isolated machine (disables host file sharing and integration). " +
				"Recommended for a clean workspace boundary.",
			Default: valueTrue,
		},
		"ORBSTACK_PATH": {Description: "Path to the orbctl binary.", Default: "orbctl"},
		"AGENT_PATH": {
			Description: "The path where to inject the Devsy agent inside the machine.",
			Default:     "/tmp/devsy",
		},
		"INACTIVITY_TIMEOUT": {
			Description: "If defined, automatically stops the machine after the inactivity period.",
			Default:     "10m",
		},
		"INJECT_GIT_CREDENTIALS": {
			Description: "If Devsy should inject git credentials into the machine.",
			Default:     valueTrue,
		},
		"INJECT_DOCKER_CREDENTIALS": {
			Description: "If Devsy should inject docker credentials into the machine.",
			Default:     valueTrue,
		},
	}
}

func buildAgent() spec.Agent {
	//nolint:gosec // manifest template literals, not credentials
	return spec.Agent{
		Path:                    "${AGENT_PATH}",
		Driver:                  "docker",
		Docker:                  &spec.Docker{Path: "docker", Install: "false"},
		InactivityTimeout:       "${INACTIVITY_TIMEOUT}",
		InjectGitCredentials:    "${INJECT_GIT_CREDENTIALS}",
		InjectDockerCredentials: "${INJECT_DOCKER_CREDENTIALS}",
		// Halting the guest transitions the machine to stopped, which is how the
		// inactivity timeout stops it.
		Exec: map[string]string{"shutdown": "sudo shutdown -h now || shutdown -h now"},
	}
}
