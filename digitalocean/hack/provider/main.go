package main

import (
	"maps"

	"github.com/devsy-org/providers/lib/spec"
)

const (
	machineTypeOptionName = "MACHINE_TYPE"

	providerName = "digitalocean"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description: "Devsy on DigitalOcean",
		Icon: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"digitalocean.svg",
		IconDark: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"digitalocean.svg",
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(r),
		Binaries:     spec.Binaries{"DO_PROVIDER": r.Binaries(spec.Desktop())},
		Exec: map[string]string{
			"init":     "${DO_PROVIDER} init",
			"command":  "${DO_PROVIDER} command",
			"create":   "${DO_PROVIDER} create",
			"delete":   "${DO_PROVIDER} delete",
			"start":    "${DO_PROVIDER} start",
			"stop":     "${DO_PROVIDER} stop",
			"status":   "${DO_PROVIDER} status",
			"describe": "${DO_PROVIDER} describe",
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
		"small":  profile("2 vCPUs, 8 GB memory", "g-2vcpu-8gb"),
		"medium": profile("4 vCPUs, 16 GB memory", "g-4vcpu-16gb"),
		"large":  profile("8 vCPUs, 32 GB memory", "g-8vcpu-32gb"),
	}
}

func buildOptionGroups() []spec.OptionGroup {
	return []spec.OptionGroup{
		{
			Name:           "Digital Ocean options",
			DefaultVisible: true,
			Options: []string{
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

//nolint:gosec // G101: template variables, not actual credentials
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
			Description: "The DigitalOcean token to use.",
			Required:    true,
			Password:    true,
			Command: `if [ ! -z "${DIGITALOCEAN_TOKEN}" ]; then
  echo ${DIGITALOCEAN_TOKEN}
elif [ ! -z "${DIGITALOCEAN_ACCESS_TOKEN}" ]; then
  echo ${DIGITALOCEAN_ACCESS_TOKEN}
fi`,
		},
		"REGION": {
			Description: "The digital ocean region to use. E.g. fra1",
			Required:    true,
			Default:     "fra1",
			Suggestions: []string{
				"ams2", "ams3", "blr1", "fra1", "lon1",
				"nyc1", "nyc2", "ncy3",
				"sfo1", "sfo2", "sfo3",
				"atl1", "sgp1", "tor1", "syd1",
			},
		},
	}
}

func buildInstanceOptions() spec.Options {
	return spec.Options{
		"DISK_SIZE": {
			Description: "The disk size in GB.",
			Default:     "30",
		},
		"DISK_IMAGE": {
			Description: "The disk image to use.",
			Default:     "docker-20-04",
			Suggestions: []string{
				"docker-20-04",
				"almalinux-8-x64", "almalinux-9-x64",
				"centos-7-x64", "centos-stream-9-x64", "centos-stream-8-x64",
				"debian-10-x64", "debian-12-x64", "debian-11-x64",
				"fedora-37-x64", "fedora-38-x64",
				"rockylinux-8-x64", "rockylinux-9-x64",
				"ubuntu-20-04-x64", "ubuntu-22-04-x64", "ubuntu-23-04-x64",
			},
		},
		machineTypeOptionName: {
			Description: "The machine type to use.",
			Default:     "s-4vcpu-8gb",
			Suggestions: []string{
				"s-1vcpu-2gb", "s-2vcpu-4gb", "s-4vcpu-8gb", "s-8vcpu-16gb",
				"c-2", "c-4", "c-8", "c-16", "c-32",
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

//nolint:gosec // G101: template variables, not actual credentials
func buildAgent(r *spec.Release) spec.Agent {
	return spec.Agent{
		Path:                    "${AGENT_PATH}",
		DataPath:                "${AGENT_DATA_PATH}",
		InactivityTimeout:       "${INACTIVITY_TIMEOUT}",
		InjectGitCredentials:    "${INJECT_GIT_CREDENTIALS}",
		InjectDockerCredentials: "${INJECT_DOCKER_CREDENTIALS}",
		Binaries:                spec.Binaries{"DO_PROVIDER": r.Binaries(spec.Linux())},
		Exec: map[string]string{
			"shutdown": "${DO_PROVIDER} stop",
		},
	}
}
