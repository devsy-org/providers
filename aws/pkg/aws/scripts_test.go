package aws

import (
	"testing"

	"github.com/devsy-org/providers/aws/pkg/options"
	"github.com/devsy-org/providers/lib/spec/spectest"
)

func TestUserDataIsValidShell(t *testing.T) {
	dir := t.TempDir()
	const mountPath = "/data"
	for name, config := range map[string]*options.Options{
		"docker": {DeploymentMode: options.DeploymentModeDocker},
		"kubernetes with volume and versions": {
			DeploymentMode:      options.DeploymentModeKubernetes,
			K3sVersion:          "v1.30.0+k3s1",
			K3sChannel:          "stable",
			DataVolumeSizeGB:    50,
			DataVolumeDevice:    "/dev/xvdf",
			DataVolumeMountPath: mountPath,
		},
		"inline hooks": {HookPostSSH: "echo 'x'", HookPostVolume: "ls"},
		"s3 hooks":     {HookPostSSH: "s3://bucket/a b.sh", HookPostVolume: "s3://bucket/$(x).sh"},
	} {
		t.Run(name, func(t *testing.T) {
			config.MachineFolder = dir
			spectest.Shell(t, "sh", decodeUserData(t, config))
		})
	}
}
