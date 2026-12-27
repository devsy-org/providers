package aws

import (
	"fmt"

	"al.essio.dev/pkg/shellescape"
	"github.com/devsy-org/providers/aws/pkg/options"
)

const k3sReadyLog = "/var/log/devsy-k3s-install.log"

func k3sInstallScript(config *options.Options) string {
	if !config.IsKubernetesMode() {
		return ""
	}

	versionEnv := ""
	if config.K3sVersion != "" {
		versionEnv += fmt.Sprintf(
			"export INSTALL_K3S_VERSION=%s\n",
			shellescape.Quote(config.K3sVersion),
		)
	}
	if config.K3sChannel != "" {
		versionEnv += fmt.Sprintf(
			"export INSTALL_K3S_CHANNEL=%s\n",
			shellescape.Quote(config.K3sChannel),
		)
	}

	execArgs := ""
	if config.HasDataVolume() {
		execArgs = "--data-dir " + config.DataVolumeMountPath + "/k3s"
	}

	return "\n\n" + renderScript(k3sScript,
		"@VERSION_ENV@", versionEnv,
		"@EXEC_ARGS@", execArgs,
		"@LOG@", k3sReadyLog,
		"@KUBECONFIG@", config.K3sKubeconfigPath(),
	)
}
