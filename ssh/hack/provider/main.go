package main

import (
	"github.com/devsy-org/providers/lib/spec"
)

const (
	providerName = "ssh"
	iconURL      = "https://raw.githubusercontent.com/devsy-org/devsy/main/" +
		"desktop/src/renderer/public/icons/providers/ssh.svg"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Description:  "Devsy on SSH",
		Icon:         iconURL,
		IconDark:     iconURL,
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(),
		Binaries:     spec.Binaries{"SSH_PROVIDER": r.Binaries(spec.Desktop())},
		Exec: map[string]string{
			"init":    "${SSH_PROVIDER} init",
			"command": "${SSH_PROVIDER} command",
		},
	}
}

func buildOptionGroups() []spec.OptionGroup {
	return []spec.OptionGroup{
		{
			Name:           "SSH options",
			DefaultVisible: false,
			Options:        []string{"PORT", "EXTRA_FLAGS", "USE_BUILTIN_SSH"},
		},
		{
			Name:           "Agent options",
			DefaultVisible: false,
			Options: []string{
				"DOCKER_PATH", "AGENT_PATH", "INACTIVITY_TIMEOUT",
				"INJECT_DOCKER_CREDENTIALS", "INJECT_GIT_CREDENTIALS",
			},
		},
	}
}

func buildOptions() spec.Options {
	return spec.Options{
		"HOST": {
			Description: "The SSH Host to connect to. Example: my-user@my-domain.com",
			Required:    true,
		},
		"PORT": {
			Description: "The SSH Port to use. Defaults to 22",
			Default:     "22",
		},
		"EXTRA_FLAGS": {
			Description: "Extra flags to pass to the SSH command.",
		},
		"USE_BUILTIN_SSH": {
			Description: "Use the builtin SSH package.",
			Default:     "false",
			Type:        "boolean",
		},
		"DOCKER_PATH": {
			Description: "The path where to find the docker binary.",
			Default:     "docker",
		},
		"AGENT_PATH": {
			Description: "The path where to inject the Devsy agent to.",
			Command:     `printf "%s" "/tmp/${USER}/devsy/agent"`,
		},
		"INACTIVITY_TIMEOUT": {
			Description: "If defined, will automatically stop the container after the inactivity period. Example: 10m",
		},
		"INJECT_GIT_CREDENTIALS": {
			Description: "If Devsy should inject git credentials into the remote host.",
			Default:     "true",
		},
		"INJECT_DOCKER_CREDENTIALS": {
			Description: "If Devsy should inject docker credentials into the remote host.",
			Default:     "true",
		},
	}
}

func buildAgent() spec.Agent {
	//nolint:gosec // G101: These are template variables, not hardcoded credentials
	return spec.Agent{
		Path:                    "${AGENT_PATH}",
		InactivityTimeout:       "${INACTIVITY_TIMEOUT}",
		InjectGitCredentials:    "${INJECT_GIT_CREDENTIALS}",
		InjectDockerCredentials: "${INJECT_DOCKER_CREDENTIALS}",
		Docker: &spec.Docker{
			Path:    "${DOCKER_PATH}",
			Install: false,
		},
	}
}
