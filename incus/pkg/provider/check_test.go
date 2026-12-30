package provider

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckIncusAccess(t *testing.T) {
	for _, tc := range []struct{ name, marker, want string }{
		{"ready", "", ""},
		{"offline", "offline", "daemon"},
		{"project", "no-project", "INCUS_PROJECT"},
		{"denied", "fail", "INCUS_PROJECT"},
		{"profile", "", "INCUS_PROFILE"},
		{"unset project", "no-project", ""},
		{"missing", "", "PATH"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := simulator(t)
			if tc.marker != "" {
				if err := os.WriteFile(filepath.Join(root, tc.marker), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			switch tc.name {
			case "unset project":
				t.Setenv("INCUS_PROJECT", "")
			case "profile":
				t.Setenv("INCUS_PROFILE", "private-name")
			case "missing":
				t.Setenv("PATH", root)
			}
			checkAccess(t, tc.want)
			paths, err := filepath.Glob(filepath.Join(root, "devsy-*"))
			if err != nil || len(paths) != 0 {
				t.Fatalf("unexpected guest: %v %v", paths, err)
			}
		})
	}
}

func checkAccess(t *testing.T, want string) {
	t.Helper()
	err := Check(t.Context())
	if want == "" && err != nil {
		t.Fatal(err)
	}
	if want != "" &&
		(err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "private-")) {
		t.Fatalf("want a scoped %s diagnostic, got %v", want, err)
	}
}

func TestCheckCancellation(t *testing.T) {
	simulator(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Check(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
}
