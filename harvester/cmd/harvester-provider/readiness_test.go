package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const windowsOS = "windows"

func TestRockyReadinessReadsCloudInitStatusAsRoot(t *testing.T) {
	if runtime.GOOS == windowsOS {
		t.Skip("the probe needs a POSIX shell")
	}
	bin := t.TempDir()
	for name, script := range map[string]string{
		"sudo":       "#!/bin/sh\n[ \"$1\" = -n ] || exit 1\nshift\nAS_ROOT=1 exec \"$@\"\n",
		"cloud-init": "#!/bin/sh\n[ \"${AS_ROOT-}\" = 1 ] || exit 1\nexit \"$CLOUD_INIT_STATUS\"\n",
	} {
		path := filepath.Join(bin, name)
		if err := os.WriteFile(path, []byte(script), 0o700); err != nil { //nolint:gosec // stub
			t.Fatal(err)
		}
	}
	for _, profile := range []string{profileRockyPodman, profileRockyCompose} {
		probe := readinessProbe(config{CloudInitProfile: profile, ContainerRuntime: runtimePodman})
		probe = strings.ReplaceAll(probe, podmanPath, filepath.Join(bin, "no-podman"))
		for status, want := range map[string]int{
			"0": exitPodmanMissing,
			"1": exitBootstrapFailed,
			"2": exitPodmanMissing,
		} {
			cmd := exec.CommandContext(t.Context(), "/bin/sh", "-c", probe) //nolint:gosec // test
			cmd.Env = []string{"PATH=" + bin, "CLOUD_INIT_STATUS=" + status}
			var exit *exec.ExitError
			if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != want {
				t.Errorf("%s, cloud-init status %s: %v, want exit %d", profile, status, err, want)
			}
		}
	}
}
