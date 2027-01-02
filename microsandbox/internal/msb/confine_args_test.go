package msb

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRunArgsForAConfinedSandbox(t *testing.T) {
	args := runArgs("box", Spec{
		Image:       "image",
		BlockEgress: true,
		Snapshot:    "box-disk",
		Vsock:       &Vsock{Socket: "/run/proxy.sock", Port: 3128},
	}, "")

	assert.Subset(t, args, []string{
		"--no-net", "--vsock", "/run/proxy.sock:3128", "--from-snapshot", "box-disk",
	})
	assert.NotContains(t, args, "image")
	assert.NotContains(t, args, "--net-default-egress")
}
