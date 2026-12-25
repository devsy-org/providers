package main

import (
	"github.com/devsy-org/providers/lib/spec"
)

const (
	providerName = "terraform"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description: "Devsy on Terraform",
		Icon: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"terraform.svg",
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(),
		Binaries:     spec.Binaries{"TERRAFORM_PROVIDER": r.Binaries(spec.Desktop())},
		Exec: map[string]string{
			"init":    "${TERRAFORM_PROVIDER} init",
			"command": "${TERRAFORM_PROVIDER} command",
			"create":  "${TERRAFORM_PROVIDER} create",
			"delete":  "${TERRAFORM_PROVIDER} delete",
			"status":  "${TERRAFORM_PROVIDER} status",
		},
	}
}

func buildOptionGroups() []spec.OptionGroup {
	return []spec.OptionGroup{
		{
			Name:           "Terraform options",
			DefaultVisible: true,
			Options: []string{
				"TERRAFORM_PROJECT",
				"REGION",
				"DISK_SIZE",
				"IMAGE_DISK",
				"INSTANCE_TYPE",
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
	return spec.Options{
		"TERRAFORM_PROJECT": {
			Description: "The path or repo where the terraform files are. " +
				"E.g. ./examples/terraform or https://github.com/examples/terraform",
			Required: true,
		},
		"REGION": {
			Description: "The cloud region to create the VM in. E.g. us-west-1.",
			Required:    true,
		},
		"DISK_SIZE": {
			Description: "The disk size to use (GB).",
			Default:     "40",
		},
		"IMAGE_DISK": {
			Description: "The disk image to use.",
		},
		"INSTANCE_TYPE": {
			Description: "The machine type to use.",
		},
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

//nolint:gosec // G101: template variables, not actual credentials
func buildAgent() spec.Agent {
	return spec.Agent{
		Path:                    "${AGENT_PATH}",
		InactivityTimeout:       "${INACTIVITY_TIMEOUT}",
		InjectGitCredentials:    "${INJECT_GIT_CREDENTIALS}",
		InjectDockerCredentials: "${INJECT_DOCKER_CREDENTIALS}",
		Exec: map[string]string{
			"shutdown": "shutdown -P now",
		},
	}
}
