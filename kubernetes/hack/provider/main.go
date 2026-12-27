package main

import (
	"maps"

	"github.com/devsy-org/providers/lib/spec"
)

const (
	providerName = "kubernetes"
)

func main() {
	spec.Main(providerName, define)
}

func define(r *spec.Release) spec.Provider {
	return spec.Provider{
		Icon: "https://raw.githubusercontent.com/devsy-org/devsy/main/desktop/src/renderer/public/icons/providers/" +
			"kubernetes.svg",
		Home:         "https://github.com/devsy-org/devsy",
		Description:  "Devsy on Kubernetes",
		OptionGroups: buildOptionGroups(),
		Options:      buildOptions(),
		Agent:        buildAgent(r),
		Exec: map[string]string{
			"command": "\"${DEVSY}\" helper sh -c \"${COMMAND}\"",
		},
	}
}

func buildOptionGroups() []spec.OptionGroup {
	return []spec.OptionGroup{
		{
			Name:           "Options",
			DefaultVisible: true,
			Options:        []string{"KUBERNETES_NAMESPACE", "DISK_SIZE"},
		},
		{
			Name:    "Kubernetes Config",
			Options: []string{"KUBERNETES_CONTEXT", "KUBERNETES_CONFIG"},
		},
		{
			Name: "Advanced Options",
			Options: []string{
				"CLUSTER_ROLE", "SERVICE_ACCOUNT", "CREATE_NAMESPACE",
				"KUBECTL_PATH", "INACTIVITY_TIMEOUT", "STORAGE_CLASS",
				"PVC_ACCESS_MODE", "PVC_ANNOTATIONS", "RESOURCES",
				"POD_MANIFEST_TEMPLATE", "ARCH_DETECTION_POD_MANIFEST_TEMPLATE",
				"NODE_SELECTOR", "HELPER_RESOURCES", "HELPER_IMAGE",
				"LABELS", "DOCKERLESS_DISABLED", "DOCKERLESS_IMAGE",
			},
		},
	}
}

func buildOptions() spec.Options {
	opts := spec.Options{}
	maps.Copy(opts, buildCoreOptions())
	maps.Copy(opts, buildK8sOptions())
	maps.Copy(opts, buildAdvancedOptions())
	maps.Copy(opts, buildDockerlessOptions())
	return opts
}

func buildCoreOptions() spec.Options {
	return spec.Options{
		"DISK_SIZE": {
			Description: "The default size for the persistent volume to use.",
			Default:     "10Gi",
			Global:      true,
		},
		"KUBERNETES_CONTEXT": {
			Description: "The kubernetes context to use. E.g. my-kube-context",
		},
		"KUBERNETES_CONFIG": {
			Description: "The kubernetes config to use. E.g. /path/to/my/kube/config.yaml",
		},
		"KUBERNETES_PULL_SECRETS_ENABLED": {
			Description: "If true, Devsy will try to use the pull secrets from the current context.",
			Default:     "true",
			Type:        "boolean",
			Global:      true,
		},
		"KUBERNETES_NAMESPACE": {
			Description: "The kubernetes namespace to use",
			Command:     namespaceCommand(),
		},
	}
}

func namespaceCommand() string {
	return `NAMESPACE=$(${KUBECTL_PATH} config view --kubeconfig=${KUBERNETES_CONFIG}` +
		` --context=${KUBERNETES_CONTEXT} --minify -o jsonpath='{..namespace}' 2>/dev/null || true)
if [ -z "${NAMESPACE}" ]; then
  NAMESPACE=devsy
fi
echo $NAMESPACE`
}

func buildK8sOptions() spec.Options {
	return spec.Options{
		"CREATE_NAMESPACE": {
			Description: "If true, Devsy will try to create the namespace.",
			Default:     "true",
			Type:        "boolean",
			Global:      true,
		},
		"CLUSTER_ROLE": {
			Description: "If defined, Devsy will create a role binding for the given cluster role.",
			Global:      true,
		},
		"SERVICE_ACCOUNT": {
			Description: "If defined, Devsy will use the given service account for the dev container.",
			Global:      true,
		},
		"HELPER_IMAGE": {
			Description: "The image Devsy will use to find out the cluster architecture. Defaults to alpine.",
			Global:      true,
		},
		"HELPER_RESOURCES": {
			Description: "The resources to use for the workspace init container. E.g. requests.cpu=100m,limits.memory=1Gi",
			Global:      true,
		},
		"KUBECTL_PATH": {
			Description: "The path where to find the kubectl binary.",
			Default:     "kubectl",
			Global:      true,
		},
		"INACTIVITY_TIMEOUT": {
			Description: "If defined, will automatically stop the pod after the inactivity period. Examples: 10m, 1h",
		},
		"POD_TIMEOUT": {
			Description: "Determines how long the provider waits for the workspace pod to come up. Examples: 10m, 1h",
			Default:     "10m",
		},
		"STORAGE_CLASS": {
			Description: "If defined, Devsy will use the given storage class to create the persistent volume claim. " +
				"You will need to ensure the storage class exists in your cluster!",
			Global: true,
		},
	}
}

func buildAdvancedOptions() spec.Options {
	return spec.Options{
		"PVC_ACCESS_MODE": {
			Description: "If defined, Devsy will use the given access mode to create the persistent volume claim. " +
				"You will need to ensure the storage class support the given access mode!. E.g. RWO or ROX or RWX or RWOP",
			Global: true,
		},
		"PVC_ANNOTATIONS": {
			Description: "If defined, Devsy will use add the given annotations to the main workspace pvc",
			Global:      true,
		},
		"NODE_SELECTOR": {
			Description: "The node selector to use for the workspace pod. E.g. my-label=value,my-label-2=value-2",
			Global:      true,
		},
		"RESOURCES": {
			Description: "The resources to use for the workspace container. " +
				"E.g. requests.cpu=500m,limits.memory=5Gi,limits.gpu-vendor.example/example-gpu=1",
			Global: true,
		},
		"POD_MANIFEST_TEMPLATE": {
			Description: "Pod manifest template file path used as template to build the devsy pod. " +
				"E.g. /path/pod_manifest.yaml. Alternatively can be an inline yaml string.",
			Global: true,
			Type:   "multiline",
		},
		"ARCH_DETECTION_POD_MANIFEST_TEMPLATE": {
			Description: "Pod manifest template file path used as template to build the architecture detection pod. " +
				"E.g. /path/pod_manifest.yaml. Alternatively can be an inline yaml string.",
			Global: true,
			Type:   "multiline",
		},
		"LABELS": {
			Description: "The labels to use for the workspace pod. E.g. devsy.sh/example=value,devsy.sh/example2=value2",
			Global:      true,
		},
		"DANGEROUSLY_OVERRIDE_IMAGE": {
			Description: "Only set this if you know what you're doing! " +
				"Overrides the pod base image and could break your workspace.",
			Global:  true,
			Default: "",
		},
		"STRICT_SECURITY": {
			Description: "EXPERIMENTAL! Use at your own risk. Removes the default security context " +
				"and merges the one from POD_MANIFEST_TEMPLATE if specified.",
			Type:    "boolean",
			Default: "false",
		},
		"WORKSPACE_VOLUME_MOUNT": {
			Description: "Sets the path of the workspace volume mount. " +
				"By default it is the root of your workspace source code, " +
				"usually /workspaces/$WORKSPACE_ID. " +
				"If you intend to create multi-repo workspaces or need additional files " +
				"throughout the lifecycle of the workspace, " +
				"set this option to a parent directory of the workspace mount.",
			Type: "string",
		},
	}
}

func buildDockerlessOptions() spec.Options {
	return spec.Options{
		"DOCKERLESS_IMAGE": {
			Description: "The dockerless image to use.",
			Global:      true,
		},
		"DOCKERLESS_DISABLED": {
			Description: "If dockerless should be disabled. " +
				"Dockerless is the way Devsy uses to build images directly " +
				"within Kubernetes. If dockerless is disabled and no image is specified, " +
				"Devsy will fail instead.",
			Global:  true,
			Default: "false",
		},
	}
}

func buildAgent(r *spec.Release) spec.Agent {
	return spec.Agent{
		ContainerInactivityTimeout: "${INACTIVITY_TIMEOUT}",
		Local:                      true,
		Dockerless: &spec.Dockerless{
			Disabled: "${DOCKERLESS_DISABLED}",
			Image:    "${DOCKERLESS_IMAGE}",
		},
		Binaries: spec.Binaries{"KUBERNETES_PROVIDER": r.Binaries(spec.Desktop())},
		Driver:   "custom",
		Custom: &spec.CustomDriver{
			FindDevContainer:    "\"${KUBERNETES_PROVIDER}\" find",
			CommandDevContainer: "\"${KUBERNETES_PROVIDER}\" command",
			StartDevContainer:   "\"${KUBERNETES_PROVIDER}\" start",
			StopDevContainer:    "\"${KUBERNETES_PROVIDER}\" stop",
			RunDevContainer:     "\"${KUBERNETES_PROVIDER}\" run",
			DeleteDevContainer:  "\"${KUBERNETES_PROVIDER}\" delete",
			TargetArchitecture:  "\"${KUBERNETES_PROVIDER}\" target-architecture",
			CanReprovision:      true,
		},
	}
}
