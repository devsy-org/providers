package main

import (
	"maps"

	"github.com/devsy-org/providers/lib/spec"
)

const (
	machineTypeOptionName = "MACHINE_TYPE"

	providerName = "hetzner"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description: "Devsy on Hetzner Cloud",
		Icon: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"hetzner.svg",
		IconDark: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"hetzner.svg",
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(r),
		Binaries:     spec.Binaries{"HETZNER_PROVIDER": r.Binaries(spec.Desktop())},
		Exec: map[string]string{
			"init":     "${HETZNER_PROVIDER} init",
			"command":  "${HETZNER_PROVIDER} command",
			"create":   "${HETZNER_PROVIDER} create",
			"delete":   "${HETZNER_PROVIDER} delete",
			"start":    "${HETZNER_PROVIDER} start",
			"stop":     "${HETZNER_PROVIDER} stop",
			"status":   "${HETZNER_PROVIDER} status",
			"describe": "${HETZNER_PROVIDER} describe",
		},
		MachineProfiles: buildMachineProfiles(),
	}
}

func buildMachineProfiles() map[string]spec.MachineProfile {
	profile := func(description, size string) spec.MachineProfile {
		return spec.MachineProfile{
			Description: description,
			Options:     map[string]string{machineTypeOptionName: size},
		}
	}
	return map[string]spec.MachineProfile{
		"small":  profile("2 vCPUs, 4 GB memory", "cx23"),
		"medium": profile("4 vCPUs, 8 GB memory", "cx33"),
		"large":  profile("8 vCPUs, 16 GB memory", "cx43"),
	}
}

func buildOptionGroups() []spec.OptionGroup {
	return []spec.OptionGroup{
		{
			Name:           "Hetzner options",
			DefaultVisible: true,
			Options: []string{
				"REGION",
				"DISK_SIZE",
				"DISK_IMAGE",
				machineTypeOptionName,
			},
		},
		{
			Name:           "Agent options",
			DefaultVisible: false,
			Options: []string{
				"AGENT_PATH",
				"AGENT_DATA_PATH",
				"INACTIVITY_TIMEOUT",
				"INJECT_DOCKER_CREDENTIALS",
				"INJECT_GIT_CREDENTIALS",
			},
		},
	}
}

func buildOptions() spec.Options {
	opts := spec.Options{}
	maps.Copy(opts, buildCoreOptions())
	maps.Copy(opts, buildInstanceOptions())
	maps.Copy(opts, buildAgentOptions())
	return opts
}

func buildCoreOptions() spec.Options {
	return spec.Options{
		"TOKEN": {
			Description: "A Hetzner Cloud API token with read and write access.",
			Required:    true,
			Password:    true,
			Command: `if [ -n "${HCLOUD_TOKEN}" ]; then
  echo ${HCLOUD_TOKEN}
elif [ -n "${HETZNER_TOKEN}" ]; then
  echo ${HETZNER_TOKEN}
fi`,
		},
		"REGION": {
			Description: "The Hetzner location to use. E.g. nbg1",
			Required:    true,
			Default:     "nbg1",
			Suggestions: []string{"nbg1", "fsn1", "hel1", "ash", "hil", "sin"},
		},
	}
}

func buildInstanceOptions() spec.Options {
	return spec.Options{
		"DISK_SIZE": {
			Description: "The size of the data volume in GB, at least 10.",
			Default:     "30",
		},
		"DISK_IMAGE": {
			Description: "The server image to use.",
			Default:     "docker-ce",
			Suggestions: []string{"docker-ce", "ubuntu-24.04", "ubuntu-26.04", "debian-13"},
		},
		machineTypeOptionName: {
			Description: "The server type to use. The cx and cax types are not offered in every location.",
			Default:     "cx33",
			Suggestions: []string{
				"cx23", "cx33", "cx43", "cx53",
				"cpx22", "cpx32", "cpx42", "cpx52", "cpx62",
				"cax11", "cax21", "cax31", "cax41",
				"ccx13", "ccx23", "ccx33",
			},
		},
	}
}

func buildAgentOptions() spec.Options {
	return spec.Options{
		"INACTIVITY_TIMEOUT": {
			Description: "If defined, will automatically stop the VM after the inactivity period.",
			Default:     "10m",
		},
		"INJECT_GIT_CREDENTIALS": {
			Description: "If Devsy should inject git credentials into the remote host.",
			Default:     "true",
		},
		"INJECT_DOCKER_CREDENTIALS": {
			Description: "If Devsy should inject docker credentials into the remote host.",
			Default:     "true",
		},
		"AGENT_PATH": {
			Description: "The path where to inject the Devsy agent to.",
			Default:     "/home/devsy/.devsy/devsy",
		},
		"AGENT_DATA_PATH": {
			Description: "The path where to store the agent data.",
			Default:     "/home/devsy/.devsy/agent",
		},
	}
}

func buildAgent(r *spec.Release) spec.Agent {
	return spec.Agent{
		Path:                    "${AGENT_PATH}",
		DataPath:                "${AGENT_DATA_PATH}",
		InactivityTimeout:       "${INACTIVITY_TIMEOUT}",
		InjectGitCredentials:    "${INJECT_GIT_CREDENTIALS}",
		InjectDockerCredentials: "${INJECT_DOCKER_CREDENTIALS}",
		Binaries:                spec.Binaries{"HETZNER_PROVIDER": r.Binaries(spec.Linux())},
		Exec: map[string]string{
			"shutdown": "${HETZNER_PROVIDER} stop",
		},
	}
}
