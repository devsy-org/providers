package provider

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/devsy-org/providers/lib/machine/machinetest"
)

const (
	machineID     = "test-one"
	containerType = "container"
)

func simulator(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Incus simulator needs a POSIX shell")
	}
	root := t.TempDir()
	bin, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SIM", root)
	t.Setenv("INCUS_IMAGE", "images:ubuntu/24.04")
	t.Setenv("INCUS_PROFILE", "trusted")
	t.Setenv("INCUS_PROJECT", "team")
	t.Setenv("INCUS_TYPE", containerType)
	t.Setenv(cpuOption, "")
	t.Setenv(memoryOption, "")
	return root
}

func engine(t *testing.T, id, folder string) *machine.Engine {
	t.Helper()
	e, err := NewEngine(id, folder)
	if err != nil {
		t.Fatal(err)
	}
	e.Logf, e.Warnf = nil, nil
	return e
}

func TestLifecycle(t *testing.T) {
	root := simulator(t)
	machinetest.Conformance(t, machinetest.Harness{
		Engine:      engine,
		UniqueNames: true,
		Billable: func(t *testing.T) []string {
			t.Helper()
			paths, err := filepath.Glob(filepath.Join(root, "devsy-*"))
			if err != nil {
				t.Fatal(err)
			}
			return paths
		},
	})
}

func TestLaunch(t *testing.T) {
	for _, kind := range []string{containerType, vm} {
		t.Run(kind, func(t *testing.T) {
			root := simulator(t)
			t.Setenv("INCUS_TYPE", kind)
			e := engine(t, machineID, t.TempDir())
			if err := e.Create(t.Context()); err != nil {
				t.Fatal(err)
			}
			args, err := fs.ReadFile(os.DirFS(root), newDriver(machineID, e.Folder).name+"/args")
			if err != nil {
				t.Fatal(err)
			}
			checkLaunch(t, kind, string(args))
		})
	}
}

func checkLaunch(t *testing.T, kind, text string) {
	t.Helper()
	if !strings.Contains(text, "--profile=trusted") || strings.Contains(text, "privileged=true") {
		t.Fatal(text)
	}
	if kind == vm {
		if !strings.Contains(text, "--vm") || strings.Contains(text, "security.") {
			t.Fatal(text)
		}
	} else if !strings.Contains(text, "security.privileged=false") ||
		!strings.Contains(text, "security.nesting=true") {
		t.Fatal(text)
	}
}

func TestLostLaunchReply(t *testing.T) {
	root := simulator(t)
	e := engine(t, machineID, t.TempDir())
	if err := os.WriteFile(filepath.Join(root, "lost"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := e.Create(t.Context()); err == nil {
		t.Fatal("expected launch failure")
	}
	if status, err := e.Status(t.Context()); err != nil || status != machine.StatusNotFound {
		t.Fatalf("rollback: status=%s err=%v", status, err)
	}
}

func TestReplacementIsLeftAlone(t *testing.T) {
	root := simulator(t)
	e := engine(t, machineID, t.TempDir())
	if err := e.Create(t.Context()); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, newDriver(machineID, e.Folder).name, "attempt")
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MACHINE_ID", machineID)
	t.Setenv("MACHINE_FOLDER", e.Folder)
	t.Setenv("COMMAND", "true")
	for _, f := range []func(context.Context) error{e.Create, e.Stop, e.Start, Command, e.Delete} {
		if err := f(t.Context()); !errors.Is(err, machine.ErrNotMine) {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	data, err := fs.ReadFile(os.DirFS(filepath.Dir(path)), "attempt")
	if err != nil || string(data) != "other" {
		t.Fatalf("replacement changed: %s %v", data, err)
	}
}

func TestLookupFailure(t *testing.T) {
	root := simulator(t)
	e := engine(t, machineID, t.TempDir())
	if err := os.WriteFile(filepath.Join(root, "fail"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Status(t.Context()); err == nil {
		t.Fatal("lookup failure reported as an instance state")
	}
}

func TestCommand(t *testing.T) {
	simulator(t)
	e := engine(t, machineID, t.TempDir())
	if err := e.Create(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MACHINE_ID", machineID)
	t.Setenv("MACHINE_FOLDER", e.Folder)
	machinetest.CommandConformance(t, func(
		ctx context.Context, command string, in io.Reader, out, stderr io.Writer,
	) error {
		binary, err := os.Executable()
		if err != nil {
			return err
		}
		//nolint:gosec // Re-execute this test binary for command stream and exit status checks.
		cmd := exec.CommandContext(ctx, binary, "-test.run=^TestCommandProcess$")
		cmd.Env = append(os.Environ(), "COMMAND="+command, "RUN_COMMAND_TEST=1")
		cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, stderr
		return cmd.Run()
	})
}

func TestCommandProcess(t *testing.T) {
	if os.Getenv("RUN_COMMAND_TEST") != "1" {
		return
	}
	err := Command(t.Context())
	if err == nil {
		os.Exit(0)
	}
	if code, ok := machine.ExitCode(err); ok {
		os.Exit(code)
	}
	t.Fatal(err)
}
