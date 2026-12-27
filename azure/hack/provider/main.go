package main

import (
	"maps"

	"github.com/devsy-org/providers/lib/spec"
)

const (
	instanceSizeOptionName = "AZURE_INSTANCE_SIZE"

	providerName = "azure"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description: "Devsy on Azure Cloud",
		Icon: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"azure.svg",
		IconDark: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"azure.svg",
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(r),
		Binaries:     spec.Binaries{"AZURE_PROVIDER": r.Binaries(spec.Desktop())},
		Exec: map[string]string{
			"init":    "${AZURE_PROVIDER} init",
			"command": "${AZURE_PROVIDER} command",
			"create":  "${AZURE_PROVIDER} create",
			"delete":  "${AZURE_PROVIDER} delete",
			"start":   "${AZURE_PROVIDER} start",
			"stop":    "${AZURE_PROVIDER} stop",
			"status":  "${AZURE_PROVIDER} status",
		},
		MachineProfiles: buildMachineProfiles(),
	}
}

func buildMachineProfiles() map[string]spec.MachineProfile {
	profile := func(description, size string) spec.MachineProfile {
		return spec.MachineProfile{
			Description: description,
			Options:     map[string]string{instanceSizeOptionName: size},
		}
	}
	return map[string]spec.MachineProfile{
		"small":  profile("2 vCPUs, 8 GB memory", "Standard_D2s_v5"),
		"medium": profile("4 vCPUs, 16 GB memory", "Standard_D4s_v5"),
		"large":  profile("8 vCPUs, 32 GB memory", "Standard_D8s_v5"),
	}
}

func buildOptionGroups() []spec.OptionGroup {
	return []spec.OptionGroup{
		{
			Name:           "Azure options",
			DefaultVisible: true,
			Options: []string{
				"AZURE_SUBSCRIPTION_ID",
				"AZURE_RESOURCE_GROUP",
				"AZURE_REGION",
				"AZURE_DISK_SIZE",
				"AZURE_DISK_TYPE",
				"AZURE_IMAGE",
				instanceSizeOptionName,
				"AZURE_TAGS",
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
		{
			Name:           "Advanced options",
			DefaultVisible: false,
			Options:        []string{"AZURE_CUSTOM_DATA"},
		},
	}
}

func buildOptions() spec.Options {
	opts := spec.Options{}
	maps.Copy(opts, buildAzureOptions())
	maps.Copy(opts, buildAgentOptions())
	return opts
}

func buildAzureOptions() spec.Options {
	return spec.Options{
		"AZURE_SUBSCRIPTION_ID": {
			Description: "The azure subscription id",
			Required:    true,
			Command:     `az account show --query id --output tsv || true`,
		},
		"AZURE_RESOURCE_GROUP": {
			Description: "The azure resource group name",
			Required:    true,
			Command:     `printf "%s" "${AZURE_RESOURCE_GROUP:-$(az group list | jq '.[0].name' | tr -d '\"')}" || true`,
		},
		"AZURE_REGION": {
			Description: "The azure region to use",
			Required:    true,
			Command:     `printf "%s" "${AZURE_REGION:-}" || true`,
			Suggestions: azureRegions(),
		},
		"AZURE_DISK_SIZE": {
			Description: "The disk size to use.",
			Default:     "40",
		},
		"AZURE_IMAGE": {
			Description: "The disk image to use.",
			Default:     "Canonical:0001-com-ubuntu-server-jammy:22_04-lts-gen2:latest",
		},
		"AZURE_DISK_TYPE": {
			Description: "The disk type to use.",
			Default:     "StandardSSD_LRS",
			Suggestions: []string{
				"Standard_LRS", "StandardSSD_LRS", "StandardSSD_ZRS",
				"Premium_LRS", "PremiumV2_LRS", "Premium_ZRS",
			},
		},
		instanceSizeOptionName: {
			Description: "The machine type to use.",
			Default:     "Standard_D4s_v3",
			Suggestions: azureInstanceSizes(),
		},
		"AZURE_CUSTOM_DATA": {
			Description: "The custom data to inject into the VM. E.g. cloud-init.txt or base64 string",
		},
		"AZURE_TAGS": {
			Description: "Extra tags to apply to all created resources. " +
				"Comma separated list, e.g. myTag=myvalue,myTag2=myValue2",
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

func azureRegions() []string {
	return []string{
		"australiacentral", "australiaeast", "australiasoutheast", "brazilsouth",
		"canadacentral", "canadaeast", "centralindia", "centralus", "eastasia",
		"eastus", "eastus2", "francecentral", "germanywestcentral", "israelcentral",
		"italynorth", "japaneast", "japanwest", "jioindiawest", "koreacentral",
		"koreasouth", "northcentralus", "northeurope", "norwayeast", "polandcentral",
		"qatarcentral", "southafricanorth", "southcentralus", "southeastasia",
		"southindia", "swedencentral", "switzerlandnorth", "uaenorth", "uksouth",
		"ukwest", "westcentralus", "westeurope", "westindia", "westus", "westus2",
		"westus3",
	}
}

func azureInstanceSizes() []string {
	return []string{
		"Standard_B12ms", "Standard_B16ms", "Standard_B1ms", "Standard_B1s",
		"Standard_B20ms", "Standard_B2ms", "Standard_B2s", "Standard_B4ms",
		"Standard_B8ms", "Standard_D16s_v3", "Standard_D2s_v3", "Standard_D32s_v3",
		"Standard_D48s_v3", "Standard_D4s_v3", "Standard_D64s_v3", "Standard_D8s_v3",
		"Standard_DS1_v2", "Standard_DS2_v2", "Standard_DS3_v2", "Standard_DS4_v2",
		"Standard_DS5_v2", "Standard_E16s_v3", "Standard_E20s_v3", "Standard_E2s_v3",
		"Standard_E32s_v3", "Standard_E48s_v3", "Standard_E4s_v3", "Standard_E64s_v3",
		"Standard_E8s_v3", "Standard_F16s_v2", "Standard_F2s_v2", "Standard_F32s_v2",
		"Standard_F48s_v2", "Standard_F4s_v2", "Standard_F64s_v2", "Standard_F72s_v2",
		"Standard_F8s_v2",
	}
}

func buildAgent(r *spec.Release) spec.Agent {
	return spec.Agent{
		Path:                    "${AGENT_PATH}",
		InactivityTimeout:       "${INACTIVITY_TIMEOUT}",
		InjectGitCredentials:    "${INJECT_GIT_CREDENTIALS}",
		InjectDockerCredentials: "${INJECT_DOCKER_CREDENTIALS}",
		Binaries:                spec.Binaries{"AZURE_PROVIDER": r.Binaries(spec.Linux())},
		Exec: map[string]string{
			"shutdown": "${AZURE_PROVIDER} stop || shutdown",
		},
	}
}
