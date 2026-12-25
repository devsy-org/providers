package main

import (
	"bufio"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"
)

const (
	machineTypeOptionName = "MACHINE_TYPE"

	providerName = "hetzner"
	githubOwner  = "devsy-org"
	githubRepo   = "devsy-provider-hetzner"
)

type Provider struct {
	Name         string            `yaml:"name"`
	Version      string            `yaml:"version"`
	Description  string            `yaml:"description"`
	Icon         string            `yaml:"icon"`
	IconDark     string            `yaml:"iconDark"`
	OptionGroups []OptionGroup     `yaml:"optionGroups"`
	Options      Options           `yaml:"options"`
	Agent        Agent             `yaml:"agent"`
	Binaries     Binaries          `yaml:"binaries"`
	Exec         map[string]string `yaml:"exec"`

	MachineProfiles map[string]MachineProfile `yaml:"machineProfiles"`
}

type MachineProfile struct {
	Description string            `yaml:"description"`
	Options     map[string]string `yaml:"options"`
}

type OptionGroup struct {
	Name           string   `yaml:"name"`
	DefaultVisible bool     `yaml:"defaultVisible"`
	Options        []string `yaml:"options"`
}

type Options map[string]Option

type Option struct {
	Description string   `yaml:"description,omitempty"`
	Required    bool     `yaml:"required,omitempty"`
	Default     string   `yaml:"default,omitempty"`
	Type        string   `yaml:"type,omitempty"`
	Command     string   `yaml:"command,omitempty"`
	Password    bool     `yaml:"password,omitempty"`
	Suggestions []string `yaml:"suggestions,omitempty"`
}

type Agent struct {
	Path                    string         `yaml:"path"`
	DataPath                string         `yaml:"dataPath"`
	InactivityTimeout       string         `yaml:"inactivityTimeout"`
	InjectGitCredentials    string         `yaml:"injectGitCredentials"`
	InjectDockerCredentials string         `yaml:"injectDockerCredentials"`
	Binaries                map[string]any `yaml:"binaries"`
	Exec                    map[string]any `yaml:"exec"`
}

type Binaries struct {
	HetznerProvider []Binary `yaml:"HETZNER_PROVIDER"`
}

type Binary struct {
	OS       string `yaml:"os"`
	Arch     string `yaml:"arch"`
	Path     string `yaml:"path"`
	Checksum string `yaml:"checksum"`
}

type buildConfig struct {
	version     string
	projectRoot string
	isRelease   bool
	checksums   map[string]string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return errors.New("expected version as argument")
	}

	cfg, err := newBuildConfig(os.Args[1])
	if err != nil {
		return err
	}

	provider := buildProvider(cfg)

	output, err := yaml.Marshal(provider)
	if err != nil {
		return fmt.Errorf("marshal yaml: %w", err)
	}

	_, err = os.Stdout.Write(output)
	return err
}

func newBuildConfig(version string) (*buildConfig, error) {
	checksums, err := parseChecksums("./dist/checksums.txt")
	if err != nil {
		return nil, fmt.Errorf("parse checksums: %w", err)
	}

	projectRoot := os.Getenv("PROJECT_ROOT")
	if projectRoot == "" {
		owner := getEnvOrDefault("GITHUB_OWNER", githubOwner)
		projectRoot = fmt.Sprintf(
			"https://github.com/%s/%s/releases/download/%s",
			owner,
			githubRepo,
			version,
		)
	}

	isRelease := strings.Contains(projectRoot, "github.com") &&
		strings.Contains(projectRoot, "/releases/")

	return &buildConfig{
		version:     version,
		projectRoot: projectRoot,
		isRelease:   isRelease,
		checksums:   checksums,
	}, nil
}

func buildProvider(cfg *buildConfig) Provider {
	return Provider{
		Name:        providerName,
		Version:     cfg.version,
		Description: "Devsy on Hetzner Cloud",
		Icon: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"hetzner.svg",
		IconDark: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"hetzner.svg",
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(cfg),
		Binaries:     buildBinaries(cfg, allPlatforms()),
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

func buildMachineProfiles() map[string]MachineProfile {
	profile := func(description, size string) MachineProfile {
		return MachineProfile{
			Description: description,
			Options:     map[string]string{machineTypeOptionName: size},
		}
	}
	return map[string]MachineProfile{
		"small":  profile("2 vCPUs, 4 GB memory", "cx23"),
		"medium": profile("4 vCPUs, 8 GB memory", "cx33"),
		"large":  profile("8 vCPUs, 16 GB memory", "cx43"),
	}
}

func buildOptionGroups() []OptionGroup {
	return []OptionGroup{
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

func buildOptions() Options {
	opts := Options{}
	maps.Copy(opts, buildCoreOptions())
	maps.Copy(opts, buildInstanceOptions())
	maps.Copy(opts, buildAgentOptions())
	return opts
}

func buildCoreOptions() Options {
	return Options{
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

func buildInstanceOptions() Options {
	return Options{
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

func buildAgentOptions() Options {
	return Options{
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

func buildAgent(cfg *buildConfig) Agent {
	return Agent{
		Path:                    "${AGENT_PATH}",
		DataPath:                "${AGENT_DATA_PATH}",
		InactivityTimeout:       "${INACTIVITY_TIMEOUT}",
		InjectGitCredentials:    "${INJECT_GIT_CREDENTIALS}",
		InjectDockerCredentials: "${INJECT_DOCKER_CREDENTIALS}",
		Binaries: map[string]any{
			"HETZNER_PROVIDER": buildBinaries(cfg, linuxPlatforms()).HetznerProvider,
		},
		Exec: map[string]any{
			"shutdown": "${HETZNER_PROVIDER} stop",
		},
	}
}

func buildBinaries(cfg *buildConfig, platforms []string) Binaries {
	return Binaries{HetznerProvider: buildBinaryList(cfg, platforms)}
}

func buildBinaryList(cfg *buildConfig, platforms []string) []Binary {
	result := make([]Binary, 0, len(platforms))
	for _, platform := range platforms {
		result = append(result, buildBinary(cfg, platform))
	}
	return result
}

func buildBinary(cfg *buildConfig, platform string) Binary {
	goos, arch, _ := strings.Cut(platform, "/")

	path := cfg.projectRoot
	if !cfg.isRelease {
		if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
			base, _ := url.Parse(path)
			joined, _ := url.JoinPath(base.String(), buildDir(platform))
			path = joined
		} else {
			absPath, _ := filepath.Abs(path)
			path = filepath.Join(absPath, buildDir(platform))
		}
	}

	filename := fmt.Sprintf("devsy-provider-%s-%s-%s", providerName, goos, arch)
	if goos == "windows" {
		filename += ".exe"
	}

	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		path, _ = url.JoinPath(path, filename)
	} else {
		path = filepath.Join(path, filename)
	}

	return Binary{
		OS:       goos,
		Arch:     arch,
		Path:     path,
		Checksum: cfg.checksums[filename],
	}
}

const (
	linuxAMD64 = "linux/amd64"
	linuxARM64 = "linux/arm64"
)

func buildDir(platform string) string {
	dirs := map[string]string{
		linuxAMD64:      "build_linux_amd64_v1",
		linuxARM64:      "build_linux_arm64_v8.0",
		"darwin/amd64":  "build_darwin_amd64_v1",
		"darwin/arm64":  "build_darwin_arm64_v8.0",
		"windows/amd64": "build_windows_amd64_v1",
	}
	return dirs[platform]
}

func allPlatforms() []string {
	return []string{linuxAMD64, linuxARM64, "darwin/amd64", "darwin/arm64", "windows/amd64"}
}

func linuxPlatforms() []string {
	return []string{linuxAMD64, linuxARM64}
}

func parseChecksums(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	checksums := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if checksum, filename, ok := strings.Cut(scanner.Text(), "  "); ok {
			checksums[strings.TrimSpace(filename)] = checksum
		}
	}

	return checksums, scanner.Err()
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
