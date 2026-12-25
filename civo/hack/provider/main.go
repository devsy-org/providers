package main

import (
	"maps"

	"github.com/devsy-org/providers/lib/spec"
)

const (
	instanceTypeOptionName = "CIVO_INSTANCE_TYPE"

	providerName = "civo"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description: "Devsy on CIVO Cloud",
		Icon: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"civo.svg",
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(r),
		Binaries:     spec.Binaries{"CIVO_PROVIDER": r.Binaries(spec.Desktop())},
		Exec: map[string]string{
			"init":    "${CIVO_PROVIDER} init",
			"command": "${CIVO_PROVIDER} command",
			"create":  "${CIVO_PROVIDER} create",
			"delete":  "${CIVO_PROVIDER} delete",
			"start":   "${CIVO_PROVIDER} start",
			"stop":    "${CIVO_PROVIDER} stop",
			"status":  "${CIVO_PROVIDER} status",
		},
		MachineProfiles: buildMachineProfiles(),
	}
}

func buildMachineProfiles() map[string]spec.MachineProfile {
	profile := func(description, size string) spec.MachineProfile {
		return spec.MachineProfile{
			Description: description,
			Options:     map[string]string{instanceTypeOptionName: size},
		}
	}
	return map[string]spec.MachineProfile{
		"small":  profile("4 vCPUs, 8 GB memory", "g4s.large"),
		"medium": profile("6 vCPUs, 16 GB memory", "g4s.xlarge"),
		"large":  profile("8 vCPUs, 32 GB memory", "g4s.2xlarge"),
	}
}

func buildOptionGroups() []spec.OptionGroup {
	return []spec.OptionGroup{
		{
			Name:           "CIVO options",
			DefaultVisible: true,
			Options: []string{
				"CIVO_DISK_SIZE",
				"CIVO_DISK_IMAGE",
				instanceTypeOptionName,
			},
		},
		{
			Name:           "Agent options",
			DefaultVisible: false,
			Options: []string{
				"AGENT_PATH",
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
	opts["CIVO_TOKEN"] = spec.Option{
		Local:       true,
		Hidden:      true,
		Cache:       "5m",
		Description: "The CIVO auth token to use.",
		Command:     "${CIVO_PROVIDER} token",
	}
	return opts
}

func buildCoreOptions() spec.Options {
	return spec.Options{
		"CIVO_API_KEY": {
			Description: "The civo api key to use.",
			Required:    true,
			Password:    true,
		},
		"CIVO_REGION": {
			Description: "The civo cloud region to create the VM in. E.g. LON1",
			Required:    true,
			Suggestions: []string{
				"FRA1",
				"LON1",
				"NYC1",
				"PHX1",
			},
		},
	}
}

func buildInstanceOptions() spec.Options {
	return spec.Options{
		"CIVO_DISK_SIZE": {
			Description: "The disk size to use.",
			Default:     "40",
		},
		"CIVO_DISK_IMAGE": {
			Description: "The disk image to use.",
			Default:     "d927ad2f-5073-4ed6-b2eb-b8e61aef29a8",
		},
		instanceTypeOptionName: {
			Description: "The machine type to use.",
			Default:     "g3.large",
			Suggestions: []string{
				"g3.small",
				"g3.medium",
				"g3.large",
				"g3.xlarge",
				"g3.2xlarge",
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
			Default:     "/var/lib/toolbox/devsy",
		},
	}
}

func buildAgent(r *spec.Release) spec.Agent {
	return spec.Agent{
		Path:                    "${AGENT_PATH}",
		InactivityTimeout:       "${INACTIVITY_TIMEOUT}",
		InjectGitCredentials:    "${INJECT_GIT_CREDENTIALS}",
		InjectDockerCredentials: "${INJECT_DOCKER_CREDENTIALS}",
		Binaries:                spec.Binaries{"CIVO_PROVIDER": r.Binaries(spec.Linux())},
		Exec: map[string]string{
			"shutdown": "${CIVO_PROVIDER} stop",
		},
	}
}
