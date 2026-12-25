package cmd

import (
	"strings"
	"testing"

	"github.com/devsy-org/providers/lib/spec/spectest"
)

func TestUserDataIsValidShell(t *testing.T) {
	script, err := GetInjectKeypairScript(t.TempDir(), "machine-1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script, "scsi-0DO_Volume_machine-1 /home/devsy") {
		t.Error("the machine's volume should be mounted on the home directory")
	}
	spectest.Shell(t, "sh", script)
}
