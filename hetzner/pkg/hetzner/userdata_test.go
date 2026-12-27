package hetzner

import (
	"testing"

	"github.com/devsy-org/providers/lib/spec/spectest"
)

func TestUserDataIsValidShell(t *testing.T) {
	spectest.Shell(t, "bash", userData("ssh-ed25519 AAAA devsy\n", 42))
}
