package aws

import (
	"encoding/base64"

	"github.com/devsy-org/devsy/pkg/ssh"
	"github.com/devsy-org/providers/aws/pkg/options"
)

func GetInjectKeypairScript(config *options.Options) (string, error) {
	publicKeyBase, err := ssh.GetPublicKeyBase(config.MachineFolder)
	if err != nil {
		return "", err
	}

	if _, err := base64.StdEncoding.DecodeString(publicKeyBase); err != nil {
		return "", err
	}

	resultScript := renderScript(userDataScript, "@PUBLIC_KEY@", publicKeyBase)

	resultScript += hookSnippet("post-ssh", config.HookPostSSH)
	resultScript += dataVolumeMountScript(config)
	resultScript += k3sInstallScript(config)
	resultScript += hookSnippet("post-volume", config.HookPostVolume)

	return base64.StdEncoding.EncodeToString([]byte(resultScript)), nil
}

func dataVolumeMountScript(config *options.Options) string {
	if !config.HasDataVolume() {
		return ""
	}

	return "\n\n" + renderScript(dataVolumeScript,
		"@DEVICE@", config.DataVolumeDevice,
		"@MOUNT_PATH@", config.DataVolumeMountPath,
		"@SNAPSHOT_ID@", config.DataVolumeSnapshotID,
		"@VOLUME_ID@", config.DataVolumeID,
	)
}
