package provider

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	simState        = "SIM_STATE"
	simUnit         = "SIM_UNIT"
	serviceEnabled  = "enabled"
	serviceInactive = "inactive"
)

func TestGuestInitializationBeforeTransfer(t *testing.T) {
	root := simulator(t)
	e := engine(t, machineID, t.TempDir())
	for _, launch := range []func(context.Context) error{e.Create, e.Start} {
		if err := os.WriteFile(filepath.Join(root, "initializing"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := launch(t.Context()); err != nil {
			t.Fatal(err)
		}
		for _, state := range []string{"initializing", "starting"} {
			if _, err := os.Stat(filepath.Join(root, state)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("guest returned while still %s: %v", state, err)
			}
		}
		if err := e.Stop(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestResumedDockerReadiness(t *testing.T) {
	simulator(t)
	folder := t.TempDir()
	if err := engine(t, machineID, folder).Create(t.Context()); err != nil {
		t.Fatal(err)
	}
	d := newDriver(machineID, folder)
	for _, tc := range []struct {
		unit, state string
		ready       bool
	}{
		{serviceEnabled, "booting", false},
		{serviceEnabled, "activating", false},
		{serviceEnabled, serviceInactive, false},
		{serviceEnabled, "active", true},
		{"disabled", serviceInactive, true},
		{"", serviceInactive, true},
	} {
		t.Run(tc.unit+"-"+tc.state, func(t *testing.T) {
			t.Setenv(simUnit, tc.unit)
			t.Setenv(simState, tc.state)
			ready, err := d.dockerReady(t.Context())
			if err != nil || ready != tc.ready {
				t.Fatalf("ready=%t, err=%v", ready, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := d.dockerReady(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestFailedServiceBlocksResumeButNotCreation(t *testing.T) {
	simulator(t)
	t.Setenv(simUnit, serviceEnabled)
	t.Setenv(simState, "failed")
	e := engine(t, machineID, t.TempDir())
	if err := e.Create(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := e.Stop(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, resume := range []func(context.Context) error{e.Start, e.Start, e.Create} {
		if err := resume(
			t.Context(),
		); err == nil ||
			!strings.Contains(err.Error(), "docker.service") {
			t.Fatalf("expected a Docker startup diagnostic, got %v", err)
		}
	}
	t.Setenv(simState, "active")
	if err := engine(t, machineID, e.Folder).Start(t.Context()); err != nil {
		t.Fatalf("resume after Docker recovered: %v", err)
	}
}
