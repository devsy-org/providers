// Command provider generates provider.yaml.
// Usage: go run ./hack/provider/main.go <version> > ./dist/provider.yaml
package main

import (
	"github.com/devsy-org/providers/lib/spec"
)

const (
	providerName = "lima"
	driverDocker = "docker"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description:  "Devsy on Lima VMs",
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(),
		Binaries:     spec.Binaries{"LIMA_PROVIDER": r.Binaries(spec.Unix())},
		Exec: map[string]string{
			"init":    "${LIMA_PROVIDER} init",
			"command": "${LIMA_PROVIDER} command",
			"create":  "${LIMA_PROVIDER} create",
			"delete":  "${LIMA_PROVIDER} delete",
			"start":   "${LIMA_PROVIDER} start",
			"stop":    "${LIMA_PROVIDER} stop",
			"status":  "${LIMA_PROVIDER} status",
		},
	}
}

func buildOptionGroups() []spec.OptionGroup {
	return []spec.OptionGroup{
		{
			Name:           "VM options",
			DefaultVisible: true,
			Options: []string{
				"LIMA_RUNTIME", "LIMA_CPUS", "LIMA_MEMORY", "LIMA_DISK",
				"LIMA_VM_TYPE", "LIMA_TEMPLATE",
			},
		},
		{
			Name:           "Agent options",
			DefaultVisible: false,
			Options: []string{
				"LIMA_PATH", "AGENT_PATH", "INACTIVITY_TIMEOUT",
				"INJECT_DOCKER_CREDENTIALS", "INJECT_GIT_CREDENTIALS",
			},
		},
	}
}

func buildOptions() spec.Options {
	return spec.Options{
		"LIMA_RUNTIME": {
			Description: "Container runtime provisioned in the VM: " +
				"docker (default), podman, or nerdctl.",
			Default:     driverDocker,
			Suggestions: []string{driverDocker, "podman", "nerdctl"},
		},
		"LIMA_CPUS":   {Description: "Number of CPUs to allocate to the VM.", Default: "4"},
		"LIMA_MEMORY": {Description: "Memory (in GiB) to allocate to the VM.", Default: "8"},
		"LIMA_DISK":   {Description: "Disk size (in GiB) for the VM.", Default: "60"},
		"LIMA_VM_TYPE": {
			Description: "Lima VM type. Leave empty to auto-detect (vz on Apple " +
				"Silicon, qemu elsewhere).",
			Default:     "",
			Suggestions: []string{"vz", "qemu"},
		},
		"LIMA_TEMPLATE": {
			Description: "Override the Lima template locator. Leave empty to derive " +
				"it from LIMA_RUNTIME.",
			Default: "",
		},
		"LIMA_PATH": {Description: "Path to the limactl binary.", Default: "limactl"},
		"AGENT_PATH": {
			Description: "The path where to inject the Devsy agent inside the VM.",
			Default:     "/tmp/devsy",
		},
		"INACTIVITY_TIMEOUT": {
			Description: "If defined, automatically stops the VM after the inactivity period.",
			Default:     "10m",
		},
		"INJECT_GIT_CREDENTIALS": {
			Description: "If Devsy should inject git credentials into the VM.",
			Default:     "true",
		},
		"INJECT_DOCKER_CREDENTIALS": {
			Description: "If Devsy should inject docker credentials into the VM.",
			Default:     "true",
		},
	}
}

func buildAgent() spec.Agent {
	//nolint:gosec // G101: Inject*Credentials values are env-var placeholders, not secrets.
	return spec.Agent{
		Path:   "${AGENT_PATH}",
		Driver: driverDocker,
		Docker: &spec.Docker{
			// docker.runtime is deliberately unset: devsy does not substitute
			// ${OPTION} into it, so it auto-detects from docker.path instead.
			Path:    "${LIMA_RUNTIME}",
			Install: "false",
		},
		InactivityTimeout:       "${INACTIVITY_TIMEOUT}",
		InjectGitCredentials:    "${INJECT_GIT_CREDENTIALS}",
		InjectDockerCredentials: "${INJECT_DOCKER_CREDENTIALS}",
		// Halting the guest stops the Lima VM (how the inactivity timeout works).
		Exec: map[string]string{"shutdown": "sudo shutdown -h now || shutdown -h now"},
	}
}
