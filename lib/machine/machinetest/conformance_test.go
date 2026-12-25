package machinetest_test

import (
	"testing"
	"time"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/devsy-org/providers/lib/machine/machinetest"
)

func TestEngineAgainstFakeCloud(t *testing.T) {
	cloud := machinetest.NewCloud()
	machinetest.Conformance(t, machinetest.Harness{
		Engine: func(_ *testing.T, machineID, folder string) *machine.Engine {
			return &machine.Engine{
				Driver:    cloud.Driver(machineID),
				MachineID: machineID,
				Folder:    folder,
				Backoff:   machine.Backoff{Initial: time.Millisecond, Max: 2 * time.Millisecond},
			}
		},
		Billable: func(*testing.T) []string { return cloud.Billable() },
		Legacy: func(_ *testing.T, machineID string) {
			cloud.AddInstance(machineID, machine.StateRunning)
		},
		Duplicate: func(_ *testing.T, machineID string) {
			cloud.AddInstance(machineID, machine.StateRunning)
		},
		Faults: &machinetest.Faults{
			CreateSteps: []string{
				machinetest.StepCreateVolume,
				machinetest.StepRunInstance,
				machinetest.StepAttachVolume,
			},
			DeleteSteps: []string{machinetest.StepDeleteInstance, machinetest.StepDeleteVolume},
			FindStep:    machinetest.StepFind,
			Fail:        cloud.Fail,
			Interrupt:   cloud.OnStep,
			LoseReply:   cloud.LoseResponse,
			Clear:       cloud.ClearFaults,
		},
		Timeout: 10 * time.Second,
	})
}
