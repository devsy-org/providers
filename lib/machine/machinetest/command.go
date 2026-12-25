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

type commandCase struct {
	name    string
	command string
	stdin   string
	check   func(t *testing.T, stdout, stderr string, err error)
}

func commandCases() []commandCase {
	return []commandCase{
		{"StdoutAndStderrStaySeparate", "printf out; printf err >&2", "", checkSeparateStreams},
		{
			"StdinReachesTheCommand",
			"cat",
			"line one\nline two\n",
			checkStdout("line one\nline two\n"),
		},
		{
			"BinaryOutputIsUntouched",
			`printf '\000\001\377\r\n'`,
			"",
			checkStdout("\x00\x01\xff\r\n"),
		},
		{"ExitCodeIsTheRemoteOne", "exit 3", "", checkExitCode(3)},
		{"SuccessHasNoError", "true", "", checkStdout("")},
	}
}

func checkSeparateStreams(t *testing.T, stdout, stderr string, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if stdout != "out" || !strings.Contains(stderr, "err") || strings.Contains(stderr, "out") {
		t.Fatalf("stdout = %q, stderr = %q", stdout, stderr)
	}
}

func checkStdout(want string) func(t *testing.T, stdout, stderr string, err error) {
	return func(t *testing.T, stdout, _ string, err error) {
		t.Helper()
		if err != nil || stdout != want {
			t.Fatalf("stdout = %q, err = %v, want %q", stdout, err, want)
		}
	}
}

func checkExitCode(want int) func(t *testing.T, stdout, stderr string, err error) {
	return func(t *testing.T, _, _ string, err error) {
		t.Helper()
		if code, ok := machine.ExitCode(err); !ok || code != want {
			t.Fatalf("exit code = %d (%v) from %v, want %d", code, ok, err, want)
		}
	}
}

func CommandConformance(t *testing.T, run CommandRunner) {
	t.Helper()
	for _, tc := range commandCases() {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			var stdout, stderr bytes.Buffer
			err := run(ctx, tc.command, strings.NewReader(tc.stdin), &stdout, &stderr)
			tc.check(t, stdout.String(), stderr.String(), err)
		})
	}
}
