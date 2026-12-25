package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/resource"
)

const commandTimeout = 2 * time.Minute

var errHostKeyVerification = errors.New("SSH host key verification failed; verify the VM's host key before updating its known_hosts entry")

var errBundledBootstrap = errors.New("bundled cloud-init failed; verify the cloud image matches the profile and inspect cloud-init status and /var/log/cloud-init-output.log in the guest")

type config struct {
	Kubeconfig, Context, Namespace, VMName, Image, ImageNS, ImageType, StorageClass, CPU, Memory, Disk, SSHHost, SSHUser, SSHPort, SSHFlags, SSHPublicKey, UserData, UserDataFile, CloudInitTemplate, Network, CloudInitProfile, SSHMode, SSHKeyPath, ContainerRuntime, GuestReadyTimeout, identityFile string
}

func env(n, fallback string) string {
	if v := os.Getenv(n); v != "" {
		return v
	}
	return fallback
}
func load() config {
	return config{
		Kubeconfig:        env("KUBECONFIG", ""),
		Context:           os.Getenv("HARVESTER_CONTEXT"),
		Namespace:         env("HARVESTER_NAMESPACE", "default"),
		VMName:            env("HARVESTER_VM_NAME", env("MACHINE_ID", "devsy-workspace")),
		Image:             configuredImage(),
		ImageNS:           env("HARVESTER_IMAGE_NAMESPACE", "harvester-public"),
		ImageType:         env("HARVESTER_IMAGE_TYPE", "raw"),
		StorageClass:      os.Getenv("HARVESTER_STORAGE_CLASS"),
		CPU:               env("HARVESTER_CPU", "4"),
		Memory:            env("HARVESTER_MEMORY", "8Gi"),
		Disk:              env("HARVESTER_DISK", "40Gi"),
		SSHHost:           os.Getenv("HARVESTER_SSH_HOST"),
		SSHUser:           env("HARVESTER_SSH_USER", "ubuntu"),
		SSHPort:           env("HARVESTER_SSH_PORT", "22"),
		SSHFlags:          os.Getenv("HARVESTER_SSH_FLAGS"),
		SSHPublicKey:      os.Getenv("HARVESTER_SSH_PUBLIC_KEY"),
		UserData:          os.Getenv("HARVESTER_USER_DATA"),
		UserDataFile:      os.Getenv("HARVESTER_USER_DATA_FILE"),
		CloudInitTemplate: os.Getenv("HARVESTER_CLOUD_INIT_TEMPLATE"),
		Network:           os.Getenv("HARVESTER_NETWORK"),
		CloudInitProfile:  os.Getenv("HARVESTER_CLOUD_INIT_PROFILE"),
		SSHMode:           os.Getenv("HARVESTER_SSH_MODE"),
		SSHKeyPath:        os.Getenv("HARVESTER_SSH_KEY_PATH"),
		ContainerRuntime:  os.Getenv("HARVESTER_CONTAINER_RUNTIME"),
		GuestReadyTimeout: os.Getenv("HARVESTER_GUEST_READY_TIMEOUT"),
	}
}

func runtimeName(c config) string {
	if c.CloudInitProfile == profileRockyCompose {
		return "Podman and Compose"
	}
	if c.ContainerRuntime == runtimePodman {
		return "Podman"
	}
	return "Docker"
}

func checkGuestConfig(c config) error {
	if _, err := parseGuestReadyTimeout(c.GuestReadyTimeout); err != nil {
		return err
	}
	if _, err := containerRuntime(c); err != nil {
		return err
	}
	if err := validateSSH(c); err != nil {
		return err
	}
	if c.SSHMode == sshModeManaged {
		key, err := temporaryPublicKey()
		if err != nil {
			return err
		}
		c.SSHPublicKey = key
	}
	_, err := cloudInitUserData(c)
	return err
}

func checkNetwork(c config) error {
	if c.Network == "" {
		return nil
	}
	namespace, name := c.Namespace, c.Network
	parts := strings.Split(c.Network, "/")
	if len(parts) == 2 {
		namespace, name = parts[0], parts[1]
	}
	if len(parts) > 2 || namespace == "" || name == "" {
		return errors.New("HARVESTER_NETWORK must be NAME or NAMESPACE/NAME")
	}
	progress("Checking VM network attachment")
	_, err := kubectl(c, "get", "network-attachment-definition", name, "-n", namespace, "-o", "name", "--request-timeout=10s")
	return err
}

type imageInfo struct{ Namespace, Name, StorageClass, Format string }

func parseImageReference(ref, defaultNamespace string) (imageInfo, error) {
	parts := strings.Split(ref, "/")
	if len(parts) > 2 || ref == "" {
		return imageInfo{}, errors.New("HARVESTER_IMAGE must be IMAGE or NAMESPACE/IMAGE")
	}
	if len(parts) == 1 {
		return imageInfo{Namespace: defaultNamespace, Name: parts[0]}, nil
	}
	return imageInfo{Namespace: parts[0], Name: parts[1]}, nil
}

type metadata struct {
	Name              string            `json:"name"`
	UID               string            `json:"uid,omitempty"`
	Namespace         string            `json:"namespace"`
	Labels            map[string]string `json:"labels,omitempty"`
	Annotations       map[string]string `json:"annotations,omitempty"`
	DeletionTimestamp string            `json:"deletionTimestamp,omitempty"`
}

func (m *metadata) annotate(key, value string) {
	if m.Annotations == nil {
		m.Annotations = map[string]string{}
	}
	m.Annotations[key] = value
}

type vmVolume struct {
	Name                  string `json:"name"`
	PersistentVolumeClaim *struct {
		ClaimName string `json:"claimName"`
	} `json:"persistentVolumeClaim,omitempty"`
	CloudInitNoCloud map[string]string `json:"cloudInitNoCloud,omitempty"`
}
type vmBus struct {
	Bus string `json:"bus"`
}
type vmDisk struct {
	Name  string `json:"name"`
	Disk  *vmBus `json:"disk,omitempty"`
	CDROM *vmBus `json:"cdrom,omitempty"`
}
type vmInterface struct {
	Name   string   `json:"name"`
	Bridge struct{} `json:"bridge"`
}
type vmDomain struct {
	CPU struct {
		Cores int `json:"cores"`
	} `json:"cpu"`
	Memory struct {
		Guest string `json:"guest"`
	} `json:"memory"`
	Resources struct {
		Requests vmMemoryResource `json:"requests"`
		Limits   vmMemoryResource `json:"limits"`
	} `json:"resources"`
	Devices struct {
		Disks      []vmDisk      `json:"disks"`
		Interfaces []vmInterface `json:"interfaces"`
	} `json:"devices"`
}
type vmMemoryResource struct {
	Memory string `json:"memory"`
}
type vmMultus struct {
	NetworkName string `json:"networkName"`
}
type vmNetwork struct {
	Name   string    `json:"name"`
	Pod    *struct{} `json:"pod,omitempty"`
	Multus *vmMultus `json:"multus,omitempty"`
}
type pvcSpec struct {
	AccessModes      []string     `json:"accessModes"`
	Resources        pvcResources `json:"resources"`
	StorageClassName string       `json:"storageClassName"`
	VolumeMode       string       `json:"volumeMode"`
}
type pvcResources struct {
	Requests pvcStorageRequest `json:"requests"`
}
type pvcStorageRequest struct {
	Storage string `json:"storage"`
}
type vmManifest struct {
	APIVersion string   `json:"apiVersion"`
	Kind       string   `json:"kind"`
	Metadata   metadata `json:"metadata"`
	Spec       struct {
		RunStrategy string `json:"runStrategy"`
		Running     *bool  `json:"running,omitempty"`
		Template    struct {
			Metadata metadata `json:"metadata"`
			Spec     struct {
				Domain   vmDomain    `json:"domain"`
				Networks []vmNetwork `json:"networks"`
				Volumes  []vmVolume  `json:"volumes"`
			} `json:"spec"`
		} `json:"template"`
	} `json:"spec"`
}
type pvcManifest struct {
	APIVersion string   `json:"apiVersion"`
	Kind       string   `json:"kind"`
	Metadata   metadata `json:"metadata"`
	Spec       pvcSpec  `json:"spec"`
}
type vmStatus struct {
	Ready bool
	Phase string
}

func validateConfig(c config, operation string) error {
	if operation == "create" && c.Image == "" {
		return errors.New("HARVESTER_IMAGE is required")
	}
	if operation == "create" && c.SSHPublicKey == "" && c.UserData == "" && c.SSHHost == "" {
		return errors.New("HARVESTER_SSH_PUBLIC_KEY or a cloud-init source (HARVESTER_USER_DATA, HARVESTER_USER_DATA_FILE, HARVESTER_CLOUD_INIT_TEMPLATE) is required when SSH host discovery is enabled")
	}
	if _, err := strconv.Atoi(c.SSHPort); err != nil {
		return fmt.Errorf("HARVESTER_SSH_PORT must be numeric: %w", err)
	}
	if c.ImageType != "raw" && c.ImageType != "qcow2" && c.ImageType != "iso" {
		return errors.New("HARVESTER_IMAGE_TYPE must be raw, qcow2, or iso")
	}
	return nil
}
func buildVMManifest(c config, image imageInfo) (vmManifest, error) {
	cpu, err := strconv.Atoi(c.CPU)
	if err != nil || cpu < 1 {
		return vmManifest{}, errors.New("HARVESTER_CPU must be a positive integer")
	}
	if c.Memory == "" || c.Disk == "" {
		return vmManifest{}, errors.New("HARVESTER_MEMORY and HARVESTER_DISK are required")
	}
	claim := c.VMName + "-rootdisk"
	if image.Format == "iso" {
		claim = c.VMName + "-blankdisk"
	}
	var m vmManifest
	m.APIVersion = "kubevirt.io/v1"
	m.Kind = "VirtualMachine"
	m.Metadata = metadata{Name: c.VMName, Namespace: c.Namespace, Labels: map[string]string{"devsy.sh/provider": "harvester", "devsy.sh/machine-id": c.VMName}}
	if c.CloudInitProfile != "" {
		m.Metadata.Annotations = map[string]string{"devsy.sh/cloud-init-profile": c.CloudInitProfile}
	}
	if c.ContainerRuntime == runtimePodman {
		m.Metadata.annotate(runtimeAnnotation, runtimePodman)
	}
	m.Spec.RunStrategy = "RerunOnFailure"
	m.Spec.Template.Metadata = metadata{Labels: map[string]string{"devsy.sh/provider": "harvester"}}
	domain := &m.Spec.Template.Spec.Domain
	domain.CPU.Cores = cpu
	domain.Memory.Guest = c.Memory
	domain.Resources.Requests = vmMemoryResource{Memory: c.Memory}
	domain.Resources.Limits = vmMemoryResource{Memory: c.Memory}
	domain.Devices.Disks = []vmDisk{{Name: "rootdisk", Disk: &vmBus{Bus: "virtio"}}}
	domain.Devices.Interfaces = []vmInterface{{Name: "default"}}
	m.Spec.Template.Spec.Networks = []vmNetwork{{Name: "default", Pod: &struct{}{}}}
	if c.Network != "" {
		m.Spec.Template.Spec.Networks = []vmNetwork{{Name: "default", Multus: &vmMultus{NetworkName: c.Network}}}
	}
	m.Spec.Template.Spec.Volumes = []vmVolume{{Name: "rootdisk", PersistentVolumeClaim: &struct {
		ClaimName string `json:"claimName"`
	}{ClaimName: claim}}}
	if image.Format == "iso" {
		m.Spec.Template.Spec.Volumes = append(m.Spec.Template.Spec.Volumes, vmVolume{Name: "installer", PersistentVolumeClaim: &struct {
			ClaimName string `json:"claimName"`
		}{ClaimName: c.VMName + "-image"}})
		domain.Devices.Disks = append(domain.Devices.Disks, vmDisk{Name: "installer", CDROM: &vmBus{Bus: "sata"}})
	}
	userData := c.UserData
	if userData == "" && c.SSHPublicKey != "" {
		userData = "#cloud-config\nusers:\n  - name: " + strconv.Quote(c.SSHUser) + "\n    sudo: ALL=(ALL) NOPASSWD:ALL\n    shell: /bin/bash\n    ssh_authorized_keys:\n      - " + strconv.Quote(c.SSHPublicKey) + "\n"
	}
	if userData != "" {
		cloudInitData := map[string]string{"userData": userData}
		if c.CloudInitProfile != "" || len(userData) > inlineUserDataLimit {
			encoded, err := compressedUserData(userData)
			if err != nil {
				return vmManifest{}, err
			}
			cloudInitData = map[string]string{"userDataBase64": encoded}
		}
		m.Spec.Template.Spec.Volumes = append(m.Spec.Template.Spec.Volumes, vmVolume{Name: "cloudinit", CloudInitNoCloud: cloudInitData})
		domain.Devices.Disks = append(domain.Devices.Disks, vmDisk{Name: "cloudinit", Disk: &vmBus{Bus: "virtio"}})
	}
	return m, nil
}
func buildPVCManifest(c config, image imageInfo) (pvcManifest, error) {
	if image.Name == "" || image.StorageClass == "" {
		return pvcManifest{}, errors.New("harvester image metadata must include a storage class")
	}
	claim := c.VMName + "-rootdisk"
	annotations := map[string]string{"harvesterhci.io/imageId": image.Namespace + "/" + image.Name}
	if image.Format == "iso" {
		claim = c.VMName + "-image"
	}
	return pvcManifest{
		APIVersion: "v1",
		Kind:       "PersistentVolumeClaim",
		Metadata: metadata{
			Name:        claim,
			Namespace:   c.Namespace,
			Annotations: annotations,
			Labels:      map[string]string{"devsy.sh/provider": "harvester", "devsy.sh/machine-id": c.VMName},
		},
		Spec: pvcSpec{
			AccessModes:      []string{"ReadWriteMany"},
			Resources:        pvcResources{Requests: pvcStorageRequest{Storage: c.Disk}},
			StorageClassName: image.StorageClass,
			VolumeMode:       "Block",
		},
	}, nil
}
func buildBlankPVCManifest(c config, image imageInfo) pvcManifest {
	return pvcManifest{
		APIVersion: "v1",
		Kind:       "PersistentVolumeClaim",
		Metadata: metadata{
			Name:      c.VMName + "-blankdisk",
			Namespace: c.Namespace,
			Labels:    map[string]string{"devsy.sh/provider": "harvester", "devsy.sh/machine-id": c.VMName},
		},
		Spec: pvcSpec{
			AccessModes:      []string{"ReadWriteMany"},
			Resources:        pvcResources{Requests: pvcStorageRequest{Storage: c.Disk}},
			StorageClassName: c.StorageClass,
			VolumeMode:       "Block",
		},
	}
}
func statusForVM(s *vmStatus, notFound bool) string {
	if notFound || s == nil {
		return "NotFound"
	}
	switch strings.ToLower(s.Phase) {
	case "running":
		return "Running"
	case "stopped", "halted":
		return "Stopped"
	default:
		if s.Ready {
			return "Running"
		}
		return "Busy"
	}
}
func isNotFoundError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Error from server (NotFound)")
}

func kubectlPath() string {
	if path := os.Getenv("HARVESTER_KUBECTL_PATH"); path != "" && path != "kubectl" {
		return path
	}
	return env("KUBECTL", "kubectl")
}

func requestVMStart(c config) error {
	endpoint := fmt.Sprintf("/apis/subresources.kubevirt.io/v1/namespaces/%s/virtualmachines/%s/start", c.Namespace, c.VMName)
	_, err := kubectlInput(c, []byte("{}"), "replace", "--raw", endpoint, "-f", "-")
	return err
}

func kubectl(c config, args ...string) ([]byte, error) {
	return kubectlInput(c, nil, args...)
}
func kubectlInput(c config, input []byte, args ...string) ([]byte, error) {
	return kubectlInputContext(context.Background(), c, input, args...)
}

func kubectlInputContext(parent context.Context, c config, input []byte, args ...string) ([]byte, error) {
	prefix := []string{}
	if c.Kubeconfig != "" {
		prefix = append(prefix, "--kubeconfig", c.Kubeconfig)
	}
	if c.Context != "" {
		prefix = append(prefix, "--context", c.Context)
	}
	ctx, cancel := context.WithTimeout(parent, commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, kubectlPath(), append(prefix, args...)...)
	cmd.WaitDelay = time.Second
	cmd.Stdin = bytes.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return out, fmt.Errorf("kubectl: %s: %w", strings.TrimSpace(stderr.String()), err)
	}
	return out, nil
}
func createJSON(c config, object any) error {
	payload, err := json.Marshal(object)
	if err != nil {
		return err
	}
	args := []string{}
	if c.Kubeconfig != "" {
		args = append(args, "--kubeconfig", c.Kubeconfig)
	}
	if c.Context != "" {
		args = append(args, "--context", c.Context)
	}
	args = append(args, "create", "-f", "-")
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, kubectlPath(), args...)
	cmd.Stdin = strings.NewReader(string(payload))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
func apply(c config) error {
	if _, err := parseGuestReadyTimeout(c.GuestReadyTimeout); err != nil {
		return err
	}
	reused, err := reuseExistingVM(&c)
	if err != nil {
		return err
	}
	if !reused {
		runtime, err := containerRuntime(c)
		if err != nil {
			return err
		}
		c.ContainerRuntime = runtime
		if err := provisionVM(c); err != nil {
			return err
		}
	}
	if err := waitForVM(c, "Running"); err != nil {
		return err
	}
	if err := waitForGuest(c); err != nil {
		return err
	}
	progress("Machine ready")
	return nil
}

func reuseExistingVM(c *config) (bool, error) {
	out, err := kubectl(*c, "get", "virtualmachine", c.VMName, "-n", c.Namespace, "-o", "json", "--ignore-not-found")
	if err != nil {
		return false, err
	}
	if len(bytes.TrimSpace(out)) == 0 {
		return false, nil
	}
	var vm struct {
		Metadata metadata `json:"metadata"`
		Status   struct {
			Phase string `json:"printableStatus"`
		} `json:"status"`
	}
	if err := json.Unmarshal(out, &vm); err != nil {
		return false, fmt.Errorf("decode existing VM %s: %w", c.VMName, err)
	}
	if vm.Metadata.Labels["devsy.sh/provider"] != "harvester" || vm.Metadata.Labels["devsy.sh/machine-id"] != c.VMName {
		return false, fmt.Errorf("existing VM %s is not owned by this Harvester machine; refusing to reuse or overwrite it", c.VMName)
	}
	if vm.Metadata.DeletionTimestamp != "" {
		return false, fmt.Errorf("VM %s is deleting; wait for deletion to finish before retrying", c.VMName)
	}
	// Bootstrap options apply only at creation. Reattachment follows the VM's
	// original profile even if the saved provider configuration has changed.
	c.CloudInitProfile = vm.Metadata.Annotations["devsy.sh/cloud-init-profile"]
	supported := []string{"", profileUbuntuDocker, profileRockyPodman, profileRockyCompose}
	if !slices.Contains(supported, c.CloudInitProfile) {
		return false, errors.New("existing VM has an unsupported cloud-init profile; use the provider version that created it")
	}
	c.ContainerRuntime = vm.Metadata.Annotations[runtimeAnnotation]
	if c.ContainerRuntime == "" {
		c.ContainerRuntime = runtimeDocker
	}
	progress("Reusing existing virtual machine without changing its VM or disk definitions")
	if strings.EqualFold(vm.Status.Phase, "Stopped") || strings.EqualFold(vm.Status.Phase, "Halted") {
		progress("Requesting existing virtual machine start")
		if err := requestVMStart(*c); err != nil {
			return false, err
		}
	}
	return true, nil
}

func ensurePVC(c config, pvc pvcManifest) error {
	out, err := kubectl(c, "get", "pvc", pvc.Metadata.Name, "-n", c.Namespace, "-o", "json", "--ignore-not-found")
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(out)) == 0 {
		return createJSON(c, pvc)
	}
	var existing struct {
		Metadata metadata `json:"metadata"`
		Spec     struct {
			StorageClassName string   `json:"storageClassName"`
			VolumeMode       string   `json:"volumeMode"`
			AccessModes      []string `json:"accessModes"`
			Resources        struct {
				Requests map[string]string `json:"requests"`
			} `json:"resources"`
		} `json:"spec"`
	}
	if err := json.Unmarshal(out, &existing); err != nil {
		return fmt.Errorf("decode existing disk claim %s: %w", pvc.Metadata.Name, err)
	}
	if existing.Metadata.Labels["devsy.sh/provider"] != "harvester" || existing.Metadata.Labels["devsy.sh/machine-id"] != c.VMName || existing.Metadata.DeletionTimestamp != "" {
		return fmt.Errorf("disk claim %s is not reusable: ownership labels must match and deletion must not be in progress", pvc.Metadata.Name)
	}
	if existing.Metadata.Annotations["harvesterhci.io/imageId"] != pvc.Metadata.Annotations["harvesterhci.io/imageId"] ||
		existing.Spec.StorageClassName != pvc.Spec.StorageClassName || existing.Spec.VolumeMode != "Block" ||
		len(existing.Spec.AccessModes) != 1 || existing.Spec.AccessModes[0] != "ReadWriteMany" || !equalQuantity(existing.Spec.Resources.Requests["storage"], c.Disk) {
		return fmt.Errorf("disk claim %s does not match the requested image, storage class, size or mode; refusing to modify it", pvc.Metadata.Name)
	}
	progress("Reusing existing disk claim without changing its definition", "disk", pvc.Metadata.Name)
	return nil
}

func equalQuantity(a, b string) bool {
	x, err := resource.ParseQuantity(a)
	if err != nil {
		return false
	}
	y, err := resource.ParseQuantity(b)
	return err == nil && x.Cmp(y) == 0
}

func provisionVM(c config) (err error) {
	progress("Resolving cloud-init configuration")
	if err := validateSSH(c); err != nil {
		return err
	}
	fingerprint, submitted := "", false
	if c.SSHMode == sshModeManaged {
		key, err := newManagedKey(c)
		if err != nil {
			return err
		}
		c.SSHPublicKey, fingerprint = key.PublicKey, key.Fingerprint
		defer func() {
			if !submitted {
				err = errors.Join(err, removeManagedKey(c, fingerprint))
			}
		}()
	}
	userData, err := cloudInitUserData(c)
	if err != nil {
		return err
	}
	c.UserData = userData
	if err := validateConfig(c, "create"); err != nil {
		return err
	}
	if err := checkNetwork(c); err != nil {
		return err
	}
	progress("Resolving VM image")
	image, err := resolveImage(c)
	if err != nil {
		return err
	}
	if c.CloudInitProfile != "" && image.Format == "iso" {
		return errors.New("bundled profile requires an Ubuntu 24.04 cloud image, not an ISO; select an installed cloud image")
	}
	pvc, err := buildPVCManifest(c, image)
	if err != nil {
		return err
	}
	vm, err := buildVMManifest(c, image)
	if err != nil {
		return err
	}
	progress("Provisioning root disk")
	if err = ensurePVC(c, pvc); err != nil {
		return err
	}
	if image.Format == "iso" {
		if c.StorageClass == "" {
			return errors.New("HARVESTER_STORAGE_CLASS is required for ISO images")
		}
		if err = ensurePVC(c, buildBlankPVCManifest(c, image)); err != nil {
			return err
		}
	}
	progress("Creating virtual machine")
	if fingerprint != "" {
		vm.Metadata.annotate(keyFingerprintAnnotation, fingerprint)
	}
	// An intervening create must fail rather than overwrite another VM's spec.
	submitted = true
	return createJSON(c, vm)
}
func waitForGuest(c config) error {
	progress("Waiting for guest IP, SSH and container runtime readiness")
	budget := guestReadyTimeout(c)
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	started := time.Now()
	var lastErr error
	ipReported := false
	for ctx.Err() == nil {
		host, err := sshHostContext(ctx, c)
		if err == nil {
			if !ipReported {
				progress("Guest IP available; checking SSH and the container runtime")
				ipReported = true
			}
			probeCtx, probeCancel := context.WithTimeout(ctx, 10*time.Second)
			err = probeGuest(probeCtx, c, host)
			probeCancel()
			if err == nil {
				progress("SSH and " + runtimeName(c) + " are ready")
				return nil
			}
			if errors.Is(err, errHostKeyVerification) || errors.Is(err, errBundledBootstrap) {
				return err
			}
		} else {
			err = fmt.Errorf("guest IP discovery: %w", err)
		}
		if lastErr == nil || ctx.Err() == nil {
			lastErr = err
		}
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
	return fmt.Errorf(
		"timed out waiting for SSH and %[1]s readiness after %[2]s (budget %[3]s); "+
			"check that the VM network is reachable from this client and cloud-init installed %[1]s, "+
			"or raise HARVESTER_GUEST_READY_TIMEOUT for a slow first boot: %[4]w",
		runtimeName(c), time.Since(started).Round(time.Second), budget, lastErr)
}

func probeGuest(ctx context.Context, c config, host string) error {
	alias, identityFile, err := vmSSHIdentity(ctx, c)
	if err != nil {
		return err
	}
	c.identityFile = identityFile
	probe := readinessProbe(c)
	command := sshExecCommand(c, host, alias, probe)
	cmd := exec.CommandContext(ctx, command.Path, command.Args[1:]...)
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return fmt.Errorf("SSH/%s probe: %w", runtimeName(c), ctx.Err())
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			switch {
			case c.CloudInitProfile != "" && exit.ExitCode() == exitBootstrapFailed:
				return errBundledBootstrap
			case c.ContainerRuntime == runtimePodman && exit.ExitCode() == exitPodmanMissing:
				return errPodmanMissing
			case c.ContainerRuntime == runtimePodman && exit.ExitCode() == exitPodmanFailing:
				return errPodmanFailing
			case c.CloudInitProfile == profileRockyCompose && exit.ExitCode() == exitPodmanAPIFailing:
				return errPodmanAPIFailing
			case c.CloudInitProfile == profileRockyCompose && exit.ExitCode() == exitComposeMissing:
				return errComposeMissing
			case c.CloudInitProfile == profileRockyCompose && exit.ExitCode() == exitComposeFailing:
				return errComposeFailing
			}
		}
		if strings.Contains(string(out), "REMOTE HOST IDENTIFICATION HAS CHANGED") || strings.Contains(string(out), "Host key verification failed") {
			if c.CloudInitProfile != "" {
				return errHostKeyVerification
			}
			return fmt.Errorf("%w: %s", errHostKeyVerification, strings.TrimSpace(string(out)))
		}
		if c.CloudInitProfile != "" {
			return fmt.Errorf("SSH/%s probe failed; inspect guest cloud-init status and /var/log/cloud-init-output.log: %w", runtimeName(c), err)
		}
		return fmt.Errorf("%s: %s: %w", probeFailure(c, exit), strings.TrimSpace(string(out)), err)
	}
	return nil
}
func probeFailure(c config, exit *exec.ExitError) string {
	switch {
	case exit == nil:
		return "SSH/" + runtimeName(c) + " probe"
	case exit.ExitCode() == exitSSHFailed:
		return "SSH connection failed"
	default:
		return runtimeName(c) + " is not ready in the guest"
	}
}

func readVMStatus(ctx context.Context, c config) (*vmStatus, error) {
	out, err := kubectlInputContext(ctx, c, nil, "get", "virtualmachine", c.VMName, "-n", c.Namespace, "-o", "json")
	if err != nil {
		return nil, err
	}
	var p struct {
		Status struct {
			Ready           bool   `json:"ready"`
			PrintableStatus string `json:"printableStatus"`
		} `json:"status"`
	}
	if err := json.Unmarshal(out, &p); err != nil {
		return nil, err
	}
	return &vmStatus{Ready: p.Status.Ready, Phase: p.Status.PrintableStatus}, nil
}
func waitForVM(c config, desired string) error {
	progress("Waiting for virtual machine", "desired_state", desired)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	return waitForVMContext(ctx, c, desired)
}
func waitForVMContext(ctx context.Context, c config, desired string) error {
	lastState := ""
	var lastErr error
	for ctx.Err() == nil {
		status, err := readVMStatus(ctx, c)
		if err == nil {
			lastErr = nil
			state := statusForVM(status, false)
			if status.Phase != lastState {
				progress("Virtual machine state", "state", status.Phase)
				lastState = status.Phase
			}
			if state == desired {
				return nil
			}
		}
		if err != nil {
			lastErr = err
		}
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
	return fmt.Errorf("timed out waiting for VM %s to become %s: %w", c.VMName, desired, errors.Join(ctx.Err(), lastErr))
}
func sshHost(c config) (string, error) {
	return sshHostContext(context.Background(), c)
}

func sshHostContext(ctx context.Context, c config) (string, error) {
	if c.SSHHost != "" {
		return c.SSHHost, nil
	}
	out, err := kubectlInputContext(ctx, c, nil, "get", "vmi", c.VMName, "-n", c.Namespace, "-o", "json")
	if err != nil {
		return "", err
	}
	var p struct {
		Status struct {
			Interfaces []struct {
				Name string `json:"name"`
				IP   string `json:"ipAddress"`
			} `json:"interfaces"`
		} `json:"status"`
	}
	if err = json.Unmarshal(out, &p); err != nil {
		return "", err
	}
	for _, i := range p.Status.Interfaces {
		if i.Name == "default" && i.IP != "" {
			return i.IP, nil
		}
	}
	return "", errors.New("VM has no IP address on its default network yet")
}
func sshCommand(c config, command string) error {
	host, err := sshHost(c)
	if err != nil {
		return err
	}
	return sshRun(c, host, command)
}
func sshRun(c config, host, command string) error {
	alias, identityFile, err := vmSSHIdentity(context.Background(), c)
	if err != nil {
		return err
	}
	c.identityFile = identityFile
	x := sshExecCommand(c, host, alias, command)
	x.Stdin, x.Stdout, x.Stderr = os.Stdin, os.Stdout, os.Stderr
	return x.Run()
}
func vmSSHIdentity(ctx context.Context, c config) (string, string, error) {
	out, err := kubectlInputContext(ctx, c, nil, "get", "virtualmachine", c.VMName, "-n", c.Namespace, "-o",
		`jsonpath={.metadata.uid}{"\n"}{.metadata.annotations.devsy\.sh/ssh-key-fingerprint}`)
	if err != nil {
		return "", "", fmt.Errorf("resolve VM identity for SSH: %w", err)
	}
	uid, fingerprint, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	uid, fingerprint = strings.TrimSpace(uid), strings.TrimSpace(fingerprint)
	if uid == "" || fingerprint != "" && !strings.HasPrefix(fingerprint, "SHA256:") || strings.IndexFunc(uid, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-'
	}) >= 0 {
		return "", "", errors.New("VM has no valid UID for SSH host key verification")
	}
	identityFile, err := vmKeyPath(c, fingerprint)
	if err != nil {
		return "", "", err
	}
	return "devsy-harvester-" + uid, identityFile, nil
}

func sshExecCommand(c config, host, hostKeyAlias, command string) *exec.Cmd {
	args := []string{"-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=accept-new", "-o", "HostKeyAlias=" + hostKeyAlias, "-o", "CheckHostIP=no", "-p", c.SSHPort}
	if c.identityFile != "" {
		args = append(args, "-i", c.identityFile)
		if c.SSHMode == sshModeManaged {
			args = append(args, "-o", "IdentitiesOnly=yes", "-o", "IdentityAgent=none")
		}
	}
	flags, err := splitFlags(c.SSHFlags)
	if err != nil {
		flags = strings.Fields(c.SSHFlags)
	}
	args = append(args, flags...)
	args = append(args, c.SSHUser+"@"+host, command)
	// This is Devsy's long-lived transport, not a bounded control-plane call.
	return exec.Command("ssh", args...)
}

func ownedMetadata(c config, kind, name string) (*metadata, error) {
	out, err := kubectl(c, "get", kind, name, "-n", c.Namespace, "-o", "json", "--ignore-not-found")
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(out)) == 0 {
		return nil, nil
	}
	var obj struct {
		Metadata metadata `json:"metadata"`
	}
	if err := json.Unmarshal(out, &obj); err != nil {
		return nil, err
	}
	m := &obj.Metadata
	if m.Labels["devsy.sh/provider"] != "harvester" || m.Labels["devsy.sh/machine-id"] != c.VMName || m.UID == "" {
		return nil, fmt.Errorf("%s %s is not owned by this Harvester machine or has no UID", kind, name)
	}
	return m, nil
}

func deleteOwned(c config, kind, name, endpoint string) (*metadata, error) {
	m, err := ownedMetadata(c, kind, name)
	if err != nil || m == nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]any{"apiVersion": "v1", "kind": "DeleteOptions", "preconditions": map[string]string{"uid": m.UID}, "propagationPolicy": "Foreground"})
	if err != nil {
		return nil, err
	}
	_, err = kubectlInput(c, payload, "delete", "--raw", endpoint, "-f", "-")
	if isNotFoundError(err) {
		return m, nil
	}
	return m, err
}

func waitDeleted(c config, kind, name string, deleted *metadata) error {
	if deleted == nil {
		return nil
	}
	uid := deleted.UID
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	for {
		out, err := kubectlInputContext(ctx, c, nil, "get", kind, name, "-n", c.Namespace, "-o", "json", "--ignore-not-found")
		if err != nil {
			return err
		}
		if len(bytes.TrimSpace(out)) == 0 {
			return nil
		}
		var obj struct {
			Metadata metadata `json:"metadata"`
		}
		if err := json.Unmarshal(out, &obj); err != nil {
			return err
		}
		if obj.Metadata.UID != uid {
			return fmt.Errorf("%s %s was replaced during deletion", kind, name)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

func deleteMachine(c config) error {
	if len(c.Namespace) > 63 || !kubernetesName.MatchString(c.Namespace) {
		return fmt.Errorf("invalid Harvester namespace %q", c.Namespace)
	}
	if len(c.VMName) > 253 || !kubernetesName.MatchString(c.VMName) {
		return fmt.Errorf("invalid Harvester VM name %q", c.VMName)
	}
	progress("Deleting virtual machine; waiting for VM and dependent resources")
	vmPath := fmt.Sprintf("/apis/kubevirt.io/v1/namespaces/%s/virtualmachines/%s", c.Namespace, c.VMName)
	existing, err := deleteOwned(c, "virtualmachine", c.VMName, vmPath)
	if err != nil {
		return err
	}
	if err := waitDeleted(c, "virtualmachine", c.VMName, existing); err != nil {
		return err
	}

	progress("Virtual machine deletion confirmed; deleting disk claims")
	var failures []error
	for _, suffix := range []string{"-rootdisk", "-image", "-blankdisk"} {
		name := c.VMName + suffix
		path := fmt.Sprintf("/api/v1/namespaces/%s/persistentvolumeclaims/%s", c.Namespace, name)
		claim, err := deleteOwned(c, "pvc", name, path)
		if err == nil {
			err = waitDeleted(c, "pvc", name, claim)
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("delete disk claim %s: %w", name, err))
		}
	}
	if err := errors.Join(failures...); err != nil {
		return err
	}
	progress("VM and PVC deletion confirmed")
	fingerprint := ""
	if existing != nil {
		fingerprint = existing.Annotations[keyFingerprintAnnotation]
	}
	if err := removeManagedKey(c, fingerprint); err != nil {
		return fmt.Errorf("remove managed SSH key: %w", err)
	}
	return nil
}

func main() {
	c := load()
	op := "command"
	if len(os.Args) > 1 {
		op = os.Args[1]
	}
	switch op {
	case "image-options", "images", "init", "create", "delete", "start", "stop", "status", "command":
	default:
		op = "unknown"
	}
	if err := configureDiagnostics(c, op); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var err error
	switch op {
	case "image-options":
		err = printImageOptions(c, os.Stdout)
	case "images":
		fs := flag.NewFlagSet("images", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "Output the image catalog as JSON")
		err = fs.Parse(os.Args[2:])
		if err == nil {
			err = printImages(c, *asJSON, os.Stdout)
		}
	case "init":
		progress("Resolving cloud-init configuration")
		err = checkGuestConfig(c)
		if err == nil {
			err = checkNetwork(c)
		}
		if err == nil {
			progress("Checking Harvester API connectivity")
			_, err = kubectl(c, "version", "--request-timeout=10s")
		}
		if err == nil {
			progress("Provider initialized")
		}
	case "create":
		err = apply(c)
	case "delete":
		err = deleteMachine(c)
	case "start":
		progress("Requesting virtual machine start")
		err = requestVMStart(c)
		if err == nil {
			err = waitForVM(c, "Running")
		}
	case "stop":
		progress("Requesting virtual machine shutdown")
		_, err = kubectl(c, "patch", "virtualmachine", c.VMName, "-n", c.Namespace, "--type=merge", "-p", `{"spec":{"runStrategy":"Halted"}}`)
		if err == nil {
			err = waitForVM(c, "Stopped")
		}
	case "status":
		out, e := kubectl(c, "get", "virtualmachine", c.VMName, "-n", c.Namespace, "-o", "json")
		if e != nil {
			if isNotFoundError(e) {
				fmt.Print("NotFound")
				return
			}
			diagnosticLog.Error("Status query failed", "error", e.Error())
			os.Exit(1)
		}
		var p struct {
			Status struct {
				Ready           bool   `json:"ready"`
				PrintableStatus string `json:"printableStatus"`
			} `json:"status"`
		}
		if e = json.Unmarshal(out, &p); e != nil {
			diagnosticLog.Error("Status response invalid", "error", e.Error())
			os.Exit(1)
		}
		fmt.Print(statusForVM(&vmStatus{Ready: p.Status.Ready, Phase: p.Status.PrintableStatus}, false))
		return
	case "command":
		fs := flag.NewFlagSet("command", flag.ExitOnError)
		command := fs.String("command", "", "")
		_ = fs.Parse(os.Args[2:])
		err = sshCommand(c, *command)
	default:
		fmt.Fprintln(os.Stderr, "usage: harvester-provider {init|create|delete|start|stop|status|command|images|image-options}")
		os.Exit(2)
	}
	if err != nil {
		diagnosticLog.Error("Provider operation failed", "error", err.Error())
		os.Exit(1)
	}
}
