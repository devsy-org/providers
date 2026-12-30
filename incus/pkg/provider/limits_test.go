package provider

import (
	"io/fs"
	"os"
	"strings"
	"testing"
)

func TestPerGuestLimits(t *testing.T) {
	for _, tc := range []struct{ kind, cpu, memory string }{
		{containerType, "", ""}, {vm, "2", "4"}, {containerType, "1", ""}, {vm, "", "8"},
	} {
		t.Run(tc.kind+tc.cpu+tc.memory, func(t *testing.T) {
			root := simulator(t)
			t.Setenv("INCUS_TYPE", tc.kind)
			t.Setenv(cpuOption, tc.cpu)
			t.Setenv(memoryOption, tc.memory)
			e := engine(t, machineID, t.TempDir())
			if err := e.Create(t.Context()); err != nil {
				t.Fatal(err)
			}
			data, err := fs.ReadFile(os.DirFS(root), newDriver(machineID, e.Folder).name+"/args")
			if err != nil {
				t.Fatal(err)
			}
			checkLimit(t, string(data), "limits.cpu=", tc.cpu)
			memory := tc.memory
			if memory != "" {
				memory += "GiB"
			}
			checkLimit(t, string(data), "limits.memory=", memory)
		})
	}
}

func checkLimit(t *testing.T, args, key, value string) {
	t.Helper()
	if value == "" {
		if strings.Contains(args, key) {
			t.Fatalf("unexpected override of %s: %s", key, args)
		}
		return
	}
	if !strings.Contains(args, "-c\n"+key+value+"\n") {
		t.Fatalf("missing %s%s: %s", key, value, args)
	}
}

func TestInvalidSizeNeverLaunches(t *testing.T) {
	for _, option := range []string{cpuOption, memoryOption} {
		for _, value := range []string{"-1", "0", "2.5", "2GiB", "1-3", "4294967296"} {
			t.Run(option+value, func(t *testing.T) {
				root := simulator(t)
				t.Setenv(option, value)
				err := engine(t, machineID, t.TempDir()).Create(t.Context())
				if err == nil || !strings.Contains(err.Error(), option) {
					t.Fatalf("expected option error: %v", err)
				}
				entries, err := os.ReadDir(root)
				if err != nil || len(entries) != 0 {
					t.Fatalf("unexpected resources: %v %v", entries, err)
				}
			})
		}
	}
}
