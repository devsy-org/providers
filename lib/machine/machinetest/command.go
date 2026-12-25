package machinetest

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/devsy-org/providers/lib/machine"
)

type CommandRunner func(ctx context.Context, command string, stdin io.Reader, stdout, stderr io.Writer) error

func CommandConformance(t *testing.T, run CommandRunner) {
	t.Helper()
	exec := func(t *testing.T, command, stdin string) (string, string, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		var stdout, stderr bytes.Buffer
		err := run(ctx, command, strings.NewReader(stdin), &stdout, &stderr)
		return stdout.String(), stderr.String(), err
	}

	t.Run("StdoutAndStderrStaySeparate", func(t *testing.T) {
		stdout, stderr, err := exec(t, "printf out; printf err >&2", "")
		if err != nil {
			t.Fatal(err)
		}
		if stdout != "out" || !strings.Contains(stderr, "err") || strings.Contains(stderr, "out") {
			t.Fatalf("stdout = %q, stderr = %q", stdout, stderr)
		}
	})
	t.Run("StdinReachesTheCommand", func(t *testing.T) {
		stdout, _, err := exec(t, "cat", "line one\nline two\n")
		if err != nil {
			t.Fatal(err)
		}
		if stdout != "line one\nline two\n" {
			t.Fatalf("stdout = %q", stdout)
		}
	})
	t.Run("BinaryOutputIsUntouched", func(t *testing.T) {
		stdout, _, err := exec(t, `printf '\000\001\377\r\n'`, "")
		if err != nil {
			t.Fatal(err)
		}
		if stdout != "\x00\x01\xff\r\n" {
			t.Fatalf("stdout = %q", stdout)
		}
	})
	t.Run("ExitCodeIsTheRemoteOne", func(t *testing.T) {
		_, _, err := exec(t, "exit 3", "")
		code, ok := machine.ExitCode(err)
		if !ok || code != 3 {
			t.Fatalf("exit code = %d (%v) from %v, want 3", code, ok, err)
		}
	})
	t.Run("SuccessHasNoError", func(t *testing.T) {
		if _, _, err := exec(t, "true", ""); err != nil {
			t.Fatal(err)
		}
	})
}
