package main

import (
	"maps"

	"github.com/devsy-org/providers/lib/spec"
)

const (
	machineTypeOptionName = "MACHINE_TYPE"

	providerName = "gcloud"

	trueValue = "true"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description: "Devsy on Google Cloud",
		Icon: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"gcp.svg",
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(r),
		Binaries:     spec.Binaries{"GCLOUD_PROVIDER": r.Binaries(spec.Desktop())},
		Exec: map[string]string{
			"init":     "${GCLOUD_PROVIDER} init",
			"command":  "${GCLOUD_PROVIDER} command",
			"create":   "${GCLOUD_PROVIDER} create",
			"delete":   "${GCLOUD_PROVIDER} delete",
			"start":    "${GCLOUD_PROVIDER} start",
			"stop":     "${GCLOUD_PROVIDER} stop",
			"status":   "${GCLOUD_PROVIDER} status",
			"describe": "${GCLOUD_PROVIDER} describe",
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
		"small":  profile("2 vCPUs, 8 GB memory", "e2-standard-2"),
		"medium": profile("4 vCPUs, 16 GB memory", "e2-standard-4"),
		"large":  profile("8 vCPUs, 32 GB memory", "e2-standard-8"),
	}
}

func buildOptionGroups() []spec.OptionGroup {
	return []spec.OptionGroup{
		{
			Name: "GCloud options",
			Options: []string{
				"PROJECT",
				"ZONE",
				"KEY_FILE",
				"DISK_SIZE",
				"DISK_IMAGE",
				machineTypeOptionName,
				"NETWORK",
				"SUBNETWORK",
				"TAG",
				"SERVICE_ACCOUNT",
				"PUBLIC_IP_ENABLED",
			},
		},
		{
			Name: "Agent options",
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
	opts["GCLOUD_PROVIDER_TOKEN"] = spec.Option{
		Local:       true,
		Hidden:      true,
		Cache:       "5m",
		Description: "The Google Cloud auth token to use.",
		Command:     "${GCLOUD_PROVIDER} token",
	}
	return opts
}

func buildCoreOptions() spec.Options {
	return spec.Options{
		"PROJECT": {
			Description: "The project id to use.",
			Required:    true,
			Command:     `gcloud config list --quiet --verbosity=error --format "value(core.project)" 2>/dev/null || true`,
		},
		"ZONE": {
			Description: "The Google Cloud zone to create the VM in, e.g. europe-west1-d.",
			Required:    true,
			Command:     zoneCommand(),
			Suggestions: defaultZones,
		},
		"KEY_FILE": {
			Description: "Path to a service-account JSON key.",
			Local:       true,
		},
	}
}

func zoneCommand() string {
	return `gcloud config list --quiet --verbosity=error` +
		` --format "value(compute.zone)" 2>/dev/null || true`
}

//nolint:gochecknoglobals // static configuration data
var defaultZones = []string{
	"asia-east1-a",
	"asia-east1-b",
	"asia-east1-c",
	"asia-east2-a",
	"asia-east2-b",
	"asia-east2-c",
	"asia-northeast1-a",
	"asia-northeast1-c",
	"asia-northeast2-b",
	"asia-northeast3-b",
	"asia-south1-a",
	"asia-south1-b",
	"asia-southeast1-a",
	"europe-north1-a",
	"europe-north1-b",
	"europe-north1-c",
	"europe-west1-b",
	"europe-west1-c",
	"europe-west1-d",
	"europe-west2-a",
	"europe-west2-b",
	"europe-west2-c",
	"europe-west3-a",
	"europe-west3-b",
	"europe-west3-c",
	"europe-west4-a",
	"europe-west4-b",
	"europe-west4-c",
	"europe-west9-a",
	"europe-west9-b",
	"europe-west9-c",
	"me-central1-a",
	"me-central1-b",
	"me-central1-c",
	"me-west1-a",
	"me-west1-b",
	"me-west1-c",
	"northamerica-northeast1-a",
	"northamerica-northeast1-b",
	"northamerica-northeast1-c",
	"southamerica-east1-a",
	"southamerica-east1-b",
	"southamerica-east1-c",
	"southamerica-west1-a",
	"southamerica-west1-b",
	"southamerica-west1-c",
	"us-central1-a",
	"us-central1-b",
	"us-central1-f",
	"us-east1-b",
	"us-east1-c",
	"us-east1-d",
	"us-east4-a",
	"us-east4-b",
	"us-east4-c",
	"us-south1-a",
	"us-south1-b",
	"us-south1-c",
	"us-west1-a",
	"us-west1-b",
	"us-west1-c",
	"us-west2-a",
	"us-west2-b",
	"us-west2-c",
	"us-west4-a",
	"us-west4-b",
	"us-west4-c",
}

func buildInstanceOptions() spec.Options {
	return spec.Options{
		"NETWORK": {
			Description: "The network id to use.",
		},
		"SUBNETWORK": {
			Description: "The subnetwork id to use.",
		},
		"TAG": {
			Description: "A tag to attach to the instance.",
			Default:     "devsy",
		},
		"DISK_SIZE": {
			Description: "The disk size to use (GB).",
			Default:     "40",
		},
		"DISK_IMAGE": {
			Description: "The disk image to use.",
			Default:     "projects/cos-cloud/global/images/cos-101-17162-127-5",
		},
		"SERVICE_ACCOUNT": {
			Description: "A service account to attach.",
			Default:     "",
		},
		"PUBLIC_IP_ENABLED": {
			Description: "Use a public ip to access the instance.",
			Default:     trueValue,
		},
		machineTypeOptionName: {
			Description: "The machine type to use.",
			Default:     "c2-standard-4",
			Suggestions: []string{
				"f1-micro", "e2-small", "e2-medium",
				"n2-standard-2", "n2-standard-4", "n2-standard-8", "n2-standard-16",
				"n2-highcpu-8", "n2-highcpu-16",
				"c2-standard-4", "c2-standard-8", "c2-standard-16", "c2-standard-30",
				"g2-standard-4", "g2-standard-8", "g2-standard-12", "g2-standard-16",
				"a2-highgpu-1g", "a2-highgpu-2g",
			},
		},
	}
}

func buildAgentOptions() spec.Options {
	return spec.Options{
		"INACTIVITY_TIMEOUT": {
			Description: "If defined, will automatically stop the VM after the inactivity period.",
			Default:     "5m",
		},
		"INJECT_GIT_CREDENTIALS": {
			Description: "If Devsy should inject git credentials into the remote host.",
			Default:     trueValue,
		},
		"INJECT_DOCKER_CREDENTIALS": {
			Description: "If Devsy should inject docker credentials into the remote host.",
			Default:     trueValue,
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
		Binaries:                spec.Binaries{"GCLOUD_PROVIDER": r.Binaries(spec.Linux())},
		Exec: map[string]string{
			"shutdown": "${GCLOUD_PROVIDER} stop --raw",
		},
	}
}
