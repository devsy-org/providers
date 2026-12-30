package provider

import (
	"testing"

	"github.com/devsy-org/providers/lib/machine"
)

func TestStateOfKeepsPausedAndFailedInstancesManageable(t *testing.T) {
	want := map[string]machine.State{
		"Running":  machine.StateRunning,
		"Stopped":  machine.StateStopped,
		"Frozen":   machine.StateStopped,
		"Error":    machine.StateStopped,
		"Freezing": machine.StateStopping,
	}
	for status, expected := range want {
		state, err := stateOf(status)
		if err != nil || state != expected {
			t.Errorf("stateOf(%q) = %v, %v; want %v", status, state, err, expected)
		}
	}
}
