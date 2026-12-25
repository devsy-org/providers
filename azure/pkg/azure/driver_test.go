package azure

import (
	"testing"

	"github.com/devsy-org/providers/lib/machine"
)

func testEngine(cloud *fakeCloud, folder string) (*machine.Engine, fakeAPI) {
	name := machinePrefix + "one"
	api := fakeAPI{cloud: cloud, name: name}
	return &machine.Engine{
		Driver:    &Driver{API: api, Name: name},
		MachineID: name,
		Folder:    folder,
	}, api
}

func TestDeleteWithAResourceThatWasAlreadyThere(t *testing.T) {
	for _, part := range []string{PartVirtualNetwork, PartPublicIP, PartSecurityGroup} {
		t.Run(part, func(t *testing.T) {
			cloud := newFakeCloud()
			engine, api := testEngine(cloud, t.TempDir())
			if err := api.Create(t.Context(), part, ""); err != nil {
				t.Fatal(err)
			}
			if err := engine.Create(t.Context()); err != nil {
				t.Fatal(err)
			}
			if err := engine.Delete(t.Context()); err != nil {
				t.Fatal(err)
			}
			if left := cloud.billable(); len(left) != 0 {
				t.Fatalf("delete left %v", left)
			}
		})
	}
}

func TestStopReleasesAMachineStoppedFromInside(t *testing.T) {
	cloud := newFakeCloud()
	engine, api := testEngine(cloud, t.TempDir())
	if err := engine.Create(t.Context()); err != nil {
		t.Fatal(err)
	}
	cloud.locked(func() { cloud.machines[api.name].state = PowerStopped })
	stopped := false
	cloud.locked(func() { cloud.hooks["stop"] = func() { stopped = true } })
	if err := Stop(t.Context(), engine, api); err != nil {
		t.Fatal(err)
	}
	if !stopped {
		t.Fatal("stop did not deallocate the machine")
	}
}
