package main

import (
	"github.com/devsy-org/providers/lib/spec"
)

const (
	providerName = "ecs"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description: "Devsy on ECS",
		Icon: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"aws.svg",
		IconDark: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"aws.svg",
		Home:    "https://github.com/devsy-org/devsy",
		Options: buildOptions(),
		Agent:   buildAgent(r),
		Exec: map[string]string{
			"command": "\"${DEVSY}\" helper sh -c \"${COMMAND}\"",
		},
		MachineProfiles: buildMachineProfiles(),
	}
}

func buildMachineProfiles() map[string]spec.MachineProfile {
	profile := func(description, cpu, memory string) spec.MachineProfile {
		return spec.MachineProfile{
			Description: description,
			Options:     map[string]string{"TASK_CPU": cpu, "TASK_MEMORY": memory},
		}
	}
	return map[string]spec.MachineProfile{
		"small":  profile("2 vCPUs, 8 GB memory", "2 vcpu", "8 gb"),
		"medium": profile("4 vCPUs, 16 GB memory", "4 vcpu", "16 gb"),
		"large":  profile("8 vCPUs, 32 GB memory", "8 vcpu", "32 gb"),
	}
}

func buildOptions() spec.Options {
	return spec.Options{
		"CLUSTER_ID": {
			Description: "ECS Cluster ID either as ARN or ID",
			Required:    true,
		},
		"SUBNET_ID": {
			Description: "ECS Subnet ID either as ARN or ID to run the tasks in. " +
				"This can either be a private subnet with a NAT Gateway or a Public Subnet. " +
				"Depending on the type of the subnet you will need to set ASSIGN_PUBLIC_IP accordingly",
			Required: true,
		},
		"AWS_PROFILE": {
			Description: "The aws profile name to use",
			Command:     `printf "%s" "${AWS_PROFILE:-default}"`,
		},
		"TASK_ROLE_ARN": {
			Description: "ECS Task Role ARN to use for the task definition with IAM permissions " +
				"required for ECS Exec. If unset, Devsy will try to create a new role. " +
				"For more information take a look at " +
				"https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-iam-roles.html",
		},
		"EXECUTION_ROLE_ARN": {
			Description: "ECS Execution Role ARN to use for the task definition. " +
				"If unset, Devsy will try to create a new role. For more information take a look at " +
				"https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html",
		},
		"CLUSTER_ARCHITECTURE": {
			Description: "The cpu architecture of the cluster. Can be either amd64 or arm64. Defaults to amd64",
			Default:     "amd64",
			Enum:        []string{"amd64", "arm64"},
		},
		"TASK_CPU": {
			Description: "ECS Task cpu as a string. If using Fargate, make sure the combination " +
				"with TASK_MEMORY is supported. E.g. '.5 vcpu'. Learn more at " +
				"https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_definition_parameters.html#task_size",
			Default: "2 vcpu",
		},
		"TASK_MEMORY": {
			Description: "ECS Task memory as a string. If using Fargate, make sure the combination " +
				"with TASK_CPU is supported. E.g. '1 gb'. Learn more at " +
				"https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_definition_parameters.html#task_size",
			Default: "4 gb",
		},
		"LAUNCH_TYPE": {
			Description: "ECS Task Launch Type, which can be either FARGATE, ECS or EXTERNAL",
			Default:     "FARGATE",
			Enum:        []string{"FARGATE", "EC2", "EXTERNAL"},
		},
		"ASSIGN_PUBLIC_IP": {
			Description: "If the task should get a public ip assigned. " +
				"For public subnets specify ENABLED and for private subnets specify DISABLED.",
			Default: "ENABLED",
			Enum:    []string{"ENABLED", "DISABLED"},
		},
		"SECURITY_GROUP_ID": {
			Description: "ECS Security Group ID to attach to the network settings of the ECS task.",
		},
	}
}

func buildAgent(r *spec.Release) spec.Agent {
	return spec.Agent{
		ContainerInactivityTimeout: "${INACTIVITY_TIMEOUT}",
		Local:                      true,
		Binaries:                   spec.Binaries{"ECS_PROVIDER": r.Binaries(spec.Desktop())},
		DockerlessIgnorePaths:      "/managed-agents",
		Dockerless: &spec.Dockerless{
			IgnorePaths: "/managed-agents",
		},
		Driver: "custom",
		Custom: &spec.CustomDriver{
			FindDevContainer:    "${ECS_PROVIDER} find",
			CommandDevContainer: "${ECS_PROVIDER} command",
			StartDevContainer:   "${ECS_PROVIDER} start",
			StopDevContainer:    "${ECS_PROVIDER} stop",
			RunDevContainer:     "${ECS_PROVIDER} run",
			DeleteDevContainer:  "${ECS_PROVIDER} delete",
			TargetArchitecture:  "${ECS_PROVIDER} target-architecture",
		},
	}
}
