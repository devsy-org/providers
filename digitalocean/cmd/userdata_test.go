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
	for _, group := range []string{"sudo", "wheel"} {
		if !strings.Contains(script, "grep -q "+group+" /etc/group;") {
			t.Errorf("the %s group should be looked up in /etc/group", group)
		}
	}
	spectest.Shell(t, "sh", script)
}
