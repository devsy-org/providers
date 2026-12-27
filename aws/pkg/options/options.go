package options

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var (
	devicePathRe = regexp.MustCompile(`^/dev/[a-zA-Z0-9/]+$`)
	mountPathRe  = regexp.MustCompile(`^/[a-zA-Z0-9/_.-]+$`)
)

var (
	envAmi                        = "AMI"
	envDiskSize                   = "DISK_SIZE"
	envRootDevice                 = "ROOT_DEVICE"
	envInstanceType               = "INSTANCE_TYPE"
	envAWSRegion                  = "AWS_REGION"
	envSecurityGroupID            = "SECURITY_GROUP_ID"
	envSSHIngressCIDR             = "SSH_INGRESS_CIDR"
	envSubnetID                   = "SUBNET_ID"
	envVPCID                      = "VPC_ID"
	envAvailabilityZone           = "AVAILABILITY_ZONE"
	envInstanceTags               = "INSTANCE_TAGS"
	envInstanceProfileARN         = "INSTANCE_PROFILE_ARN"
	envUseNestedVirtualization    = "USE_NESTED_VIRTUALIZATION"
	envUseInstanceConnectEndpoint = "USE_INSTANCE_CONNECT_ENDPOINT"
	envInstanceConnectEndpointID  = "INSTANCE_CONNECT_ENDPOINT_ID"
	envUseSpotInstance            = "USE_SPOT_INSTANCE"
	envSpotInstanceType           = "SPOT_INSTANCE_TYPE"
	envUseSessionManager          = "USE_SESSION_MANAGER"
	envKMSKeyARNForSessionManager = "KMS_KEY_ARN_FOR_SESSION_MANAGER"
	envUseRoute53                 = "USE_ROUTE53"
	envRoute53ZoneName            = "ROUTE53_ZONE_NAME"
	envAWSAccessKeyID             = "AWS_ACCESS_KEY_ID"
	envAWSSecretAccessKey         = "AWS_SECRET_ACCESS_KEY"         //nolint:gosec // option name, not a secret
	envAWSSessionToken            = "AWS_SESSION_TOKEN"             //nolint:gosec // option name, not a secret
	envCustomAWSCredentialCommand = "CUSTOM_AWS_CREDENTIAL_COMMAND" //nolint:gosec // option name, not a secret

	// User-data hook options (optional).
	envHookPostSSH    = "HOOK_POST_SSH"
	envHookPostVolume = "HOOK_POST_VOLUME"

	// Data volume options (all optional).
	envDataVolumeSnapshotID = "DATA_VOLUME_SNAPSHOT_ID"
	envDataVolumeSize       = "DATA_VOLUME_SIZE"
	envDataVolumeDevice     = "DATA_VOLUME_DEVICE"
	envDataVolumeMountPath  = "DATA_VOLUME_MOUNT_PATH"
	envDataVolumeType       = "DATA_VOLUME_TYPE"

	// Deployment mode options.
	envDeploymentMode = "DEPLOYMENT_MODE"

	// Kubernetes (K3s) mode options (only used when deployment mode is kubernetes).
	envK3sVersion          = "K3S_VERSION"
	envK3sChannel          = "K3S_CHANNEL"
	envKubernetesNamespace = "KUBERNETES_NAMESPACE"
)

// Deployment modes select how the devcontainer is run on the instance.
const (
	DeploymentModeDocker     = "docker"
	DeploymentModeKubernetes = "kubernetes"
)

// k3sKubeconfigPath is where K3s writes its admin kubeconfig on the instance.
const k3sKubeconfigPath = "/etc/rancher/k3s/k3s.yaml"

type Options struct {
	DiskImage                  string
	DiskSizeGB                 int
	RootDevice                 string
	MachineFolder              string
	MachineID                  string
	MachineType                string
	VpcID                      string
	SubnetIDs                  []string
	AvailabilityZone           string
	SecurityGroupID            string
	SSHIngressCIDR             string
	InstanceProfileArn         string
	InstanceTags               string
	Zone                       string
	UseNestedVirtualization    bool
	UseInstanceConnectEndpoint bool
	InstanceConnectEndpointID  string
	UseSpotInstance            bool
	SpotInstanceType           string
	UseSessionManager          bool
	KmsKeyARNForSessionManager string
	UseRoute53Hostnames        bool
	Route53ZoneName            string
	CustomCredentialCommand    string
	AccessKeyID                string
	SecretAccessKey            string
	SessionToken               string

	// User-data hooks executed during instance initialization
	HookPostSSH    string
	HookPostVolume string

	// Optional secondary data volume
	DataVolumeSnapshotID string
	DataVolumeSizeGB     int
	DataVolumeDevice     string
	DataVolumeMountPath  string
	DataVolumeType       string
	DataVolumeID         string // populated at runtime after CreateVolume

	// Deployment mode: "docker" (default) or "kubernetes" (K3s on the instance).
	DeploymentMode string

	// Kubernetes (K3s) mode settings, only relevant when DeploymentMode is kubernetes.
	K3sVersion          string
	K3sChannel          string
	KubernetesNamespace string
}

// IsKubernetesMode reports whether the instance should run a K3s-backed
// Kubernetes devcontainer instead of a plain Docker devcontainer.
func (o *Options) IsKubernetesMode() bool {
	return o.DeploymentMode == DeploymentModeKubernetes
}

// K3sKubeconfigPath returns the path to the K3s admin kubeconfig on the instance.
func (o *Options) K3sKubeconfigPath() string {
	return k3sKubeconfigPath
}

// HasDataVolume reports whether a secondary data volume is configured.
func (o *Options) HasDataVolume() bool {
	return o.DataVolumeSnapshotID != "" || o.DataVolumeSizeGB > 0
}

var strTrue = "true"

func FromEnv(init, withFolder bool) (*Options, error) {
	retOptions := &Options{}

	if err := applyInstanceOptions(retOptions); err != nil {
		return nil, err
	}
	applyConnectivityOptions(retOptions)
	if err := applyDataVolume(retOptions); err != nil {
		return nil, err
	}
	if err := applyDeploymentMode(retOptions); err != nil {
		return nil, err
	}

	if init {
		return retOptions, nil
	}

	return applyMachineIdentity(retOptions, withFolder)
}

func applyInstanceOptions(o *Options) error {
	o.CustomCredentialCommand = os.Getenv(envCustomAWSCredentialCommand)
	o.HookPostSSH = os.Getenv(envHookPostSSH)
	o.HookPostVolume = os.Getenv(envHookPostVolume)

	var err error
	o.MachineType, err = fromEnvOrError(envInstanceType)
	if err != nil {
		return err
	}

	diskSizeGB, err := fromEnvOrError(envDiskSize)
	if err != nil {
		return err
	}
	o.DiskSizeGB, err = strconv.Atoi(diskSizeGB)
	if err != nil {
		return err
	}

	o.DiskImage = os.Getenv(envAmi)
	o.RootDevice = os.Getenv(envRootDevice)
	o.VpcID = os.Getenv(envVPCID)
	o.AvailabilityZone = os.Getenv(envAvailabilityZone)
	o.InstanceTags = os.Getenv(envInstanceTags)
	o.InstanceProfileArn = os.Getenv(envInstanceProfileARN)
	o.Zone = os.Getenv(envAWSRegion)
	o.UseNestedVirtualization = os.Getenv(envUseNestedVirtualization) == strTrue
	return nil
}

func applyConnectivityOptions(o *Options) {
	o.SecurityGroupID = os.Getenv(envSecurityGroupID)
	o.SSHIngressCIDR = os.Getenv(envSSHIngressCIDR)
	o.UseInstanceConnectEndpoint = os.Getenv(envUseInstanceConnectEndpoint) == strTrue
	o.InstanceConnectEndpointID = os.Getenv(envInstanceConnectEndpointID)
	o.UseSpotInstance = os.Getenv(envUseSpotInstance) == strTrue
	o.SpotInstanceType = os.Getenv(envSpotInstanceType)
	if o.SpotInstanceType == "" {
		o.SpotInstanceType = "persistent"
	}
	o.UseSessionManager = os.Getenv(envUseSessionManager) == strTrue
	o.KmsKeyARNForSessionManager = os.Getenv(envKMSKeyARNForSessionManager)
	o.UseRoute53Hostnames = os.Getenv(envUseRoute53) == strTrue
	o.Route53ZoneName = os.Getenv(envRoute53ZoneName)
	o.AccessKeyID = os.Getenv(envAWSAccessKeyID)
	o.SecretAccessKey = os.Getenv(envAWSSecretAccessKey)
	o.SessionToken = os.Getenv(envAWSSessionToken)

	if subnetIDs := os.Getenv(envSubnetID); subnetIDs != "" {
		for subnetID := range strings.SplitSeq(subnetIDs, ",") {
			if trimmed := strings.TrimSpace(subnetID); trimmed != "" {
				o.SubnetIDs = append(o.SubnetIDs, trimmed)
			}
		}
	}
}

// applyDataVolume reads and validates the optional secondary data volume settings.
func applyDataVolume(o *Options) error {
	o.DataVolumeSnapshotID = os.Getenv(envDataVolumeSnapshotID)

	o.DataVolumeDevice = envOrDefault(envDataVolumeDevice, "/dev/xvdf")
	if !devicePathRe.MatchString(o.DataVolumeDevice) {
		return fmt.Errorf(
			"invalid %s: must be a valid device path like /dev/xvdf",
			envDataVolumeDevice,
		)
	}

	o.DataVolumeMountPath = envOrDefault(envDataVolumeMountPath, "/data")
	if !mountPathRe.MatchString(o.DataVolumeMountPath) {
		return fmt.Errorf(
			"invalid %s: must be a valid absolute path like /data",
			envDataVolumeMountPath,
		)
	}

	o.DataVolumeType = envOrDefault(envDataVolumeType, "gp3")

	return applyDataVolumeSize(o)
}

func applyDataVolumeSize(o *Options) error {
	dataVolSize := os.Getenv(envDataVolumeSize)
	if dataVolSize == "" {
		return nil
	}
	size, err := strconv.Atoi(dataVolSize)
	if err != nil {
		return fmt.Errorf("invalid %s: %w", envDataVolumeSize, err)
	}
	if size < 1 {
		return fmt.Errorf("invalid %s: must be at least 1", envDataVolumeSize)
	}
	o.DataVolumeSizeGB = size
	return nil
}

func envOrDefault(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func applyMachineIdentity(o *Options, withFolder bool) (*Options, error) {
	machineID, err := fromEnvOrError("MACHINE_ID")
	if err != nil {
		return nil, err
	}
	o.MachineID = "devsy-" + machineID

	if withFolder {
		o.MachineFolder, err = fromEnvOrError("MACHINE_FOLDER")
		if err != nil {
			return nil, err
		}
	}
	return o, nil
}

// applyDeploymentMode parses and validates the deployment mode and the
// Kubernetes (K3s) settings that apply when the mode is kubernetes.
func applyDeploymentMode(o *Options) error {
	o.DeploymentMode = os.Getenv(envDeploymentMode)
	if o.DeploymentMode == "" {
		o.DeploymentMode = DeploymentModeDocker
	}
	if o.DeploymentMode != DeploymentModeDocker && o.DeploymentMode != DeploymentModeKubernetes {
		return fmt.Errorf(
			"invalid %s: must be %q or %q",
			envDeploymentMode,
			DeploymentModeDocker,
			DeploymentModeKubernetes,
		)
	}

	o.K3sVersion = os.Getenv(envK3sVersion)
	o.K3sChannel = os.Getenv(envK3sChannel)
	o.KubernetesNamespace = os.Getenv(envKubernetesNamespace)
	if o.KubernetesNamespace == "" {
		o.KubernetesNamespace = "devsy"
	}
	return nil
}

func fromEnvOrError(name string) (string, error) {
	val := os.Getenv(name)
	if val == "" {
		return "", fmt.Errorf(
			"couldn't find option %s in environment, please make sure %s is defined",
			name,
			name,
		)
	}

	return val, nil
}
