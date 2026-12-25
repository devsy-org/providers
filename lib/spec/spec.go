// Package spec describes a provider.yaml and renders it for a release.
package spec

type Provider struct {
	Name            string                    `yaml:"name"`
	Version         string                    `yaml:"version"`
	Description     string                    `yaml:"description"`
	Icon            string                    `yaml:"icon,omitempty"`
	IconDark        string                    `yaml:"iconDark,omitempty"`
	Home            string                    `yaml:"home,omitempty"`
	OptionGroups    []OptionGroup             `yaml:"optionGroups,omitempty"`
	Options         Options                   `yaml:"options"`
	Agent           Agent                     `yaml:"agent"`
	Binaries        Binaries                  `yaml:"binaries,omitempty"`
	Exec            map[string]string         `yaml:"exec"`
	MachineProfiles map[string]MachineProfile `yaml:"machineProfiles,omitempty"`
}

type OptionGroup struct {
	Name           string   `yaml:"name"`
	DefaultVisible bool     `yaml:"defaultVisible,omitempty"`
	Options        []string `yaml:"options"`
}

type Options map[string]Option

type Option struct {
	Description string   `yaml:"description,omitempty"`
	Required    bool     `yaml:"required,omitempty"`
	Password    bool     `yaml:"password,omitempty"`
	Default     string   `yaml:"default,omitempty"`
	Type        string   `yaml:"type,omitempty"`
	Command     string   `yaml:"command,omitempty"`
	Suggestions []string `yaml:"suggestions,omitempty"`
	Enum        []string `yaml:"enum,omitempty"`
	Global      bool     `yaml:"global,omitempty"`
	Local       bool     `yaml:"local,omitempty"`
	Hidden      bool     `yaml:"hidden,omitempty"`
	Cache       string   `yaml:"cache,omitempty"`
}

type MachineProfile struct {
	Description string            `yaml:"description"`
	Options     map[string]string `yaml:"options"`
}

type Agent struct {
	Path                       string            `yaml:"path,omitempty"`
	DataPath                   string            `yaml:"dataPath,omitempty"`
	ContainerInactivityTimeout string            `yaml:"containerInactivityTimeout,omitempty"`
	Local                      bool              `yaml:"local,omitempty"`
	Driver                     string            `yaml:"driver,omitempty"`
	Docker                     *Docker           `yaml:"docker,omitempty"`
	Kubernetes                 *Kubernetes       `yaml:"kubernetes,omitempty"`
	DockerlessIgnorePaths      string            `yaml:"dockerlessIgnorePaths,omitempty"`
	Dockerless                 *Dockerless       `yaml:"dockerless,omitempty"`
	Custom                     *CustomDriver     `yaml:"custom,omitempty"`
	InactivityTimeout          string            `yaml:"inactivityTimeout,omitempty"`
	InjectGitCredentials       string            `yaml:"injectGitCredentials,omitempty"`
	InjectDockerCredentials    string            `yaml:"injectDockerCredentials,omitempty"`
	Binaries                   Binaries          `yaml:"binaries,omitempty"`
	Exec                       map[string]string `yaml:"exec,omitempty"`
}

type Docker struct {
	Path    string `yaml:"path,omitempty"`
	Install any    `yaml:"install,omitempty"`
}

type Kubernetes struct {
	KubernetesConfig    string `yaml:"kubernetesConfig,omitempty"`
	KubernetesNamespace string `yaml:"kubernetesNamespace,omitempty"`
	CreateNamespace     string `yaml:"createNamespace,omitempty"`
}

type Dockerless struct {
	IgnorePaths string `yaml:"ignorePaths,omitempty"`
	Disabled    string `yaml:"disabled,omitempty"`
	Image       string `yaml:"image,omitempty"`
}

type CustomDriver struct {
	FindDevContainer    string `yaml:"findDevContainer"`
	CommandDevContainer string `yaml:"commandDevContainer"`
	StartDevContainer   string `yaml:"startDevContainer"`
	StopDevContainer    string `yaml:"stopDevContainer"`
	RunDevContainer     string `yaml:"runDevContainer"`
	DeleteDevContainer  string `yaml:"deleteDevContainer"`
	TargetArchitecture  string `yaml:"targetArchitecture"`
	CanReprovision      bool   `yaml:"canReprovision,omitempty"`
}

type Binaries map[string][]Binary

type Binary struct {
	OS       string `yaml:"os"`
	Arch     string `yaml:"arch"`
	Path     string `yaml:"path"`
	Checksum string `yaml:"checksum"`
}
