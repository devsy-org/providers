package ssh

import (
	"context"
	"io"
	"os"
	"testing"

	"github.com/devsy-org/providers/lib/machine/machinetest"
)

const (
	testHostEnv     = "DEVSY_TEST_SSH_HOST"
	testPortEnv     = "DEVSY_TEST_SSH_PORT"
	testFlagsEnv    = "DEVSY_TEST_SSH_FLAGS"
	testRequiredEnv = "DEVSY_TEST_REQUIRE_SIMULATOR"
)

func TestCommandConformance(t *testing.T) {
	host := os.Getenv(testHostEnv)
	if host == "" {
		if os.Getenv(testRequiredEnv) != "" {
			t.Fatalf("%s is not set", testHostEnv)
		}
		t.Skipf("%s is not set; point it at an SSH server to run the command checks", testHostEnv)
	}
	port := os.Getenv(testPortEnv)
	if port == "" {
		port = "22"
	}
	for _, builtin := range []string{"false", "true"} {
		t.Run("builtin="+builtin, func(t *testing.T) {
			t.Setenv("HOST", host)
			t.Setenv("PORT", port)
			t.Setenv("EXTRA_FLAGS", os.Getenv(testFlagsEnv))
			t.Setenv("AGENT_PATH", "/tmp/devsy/agent")
			t.Setenv("DOCKER_PATH", "docker")
			t.Setenv("USE_BUILTIN_SSH", builtin)
			provider, err := NewProvider()
			if err != nil {
				t.Fatal(err)
			}
			machinetest.CommandConformance(t, func(
				ctx context.Context,
				command string,
				stdin io.Reader,
				stdout, stderr io.Writer,
			) error {
				return Command(
					ctx,
					provider,
					command,
					Streams{Stdin: stdin, Stdout: stdout, Stderr: stderr},
				)
			})
		})
	}
}
