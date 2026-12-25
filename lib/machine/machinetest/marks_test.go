package machinetest

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/devsy-org/providers/lib/machine"
)

func TestAnUnmarkedLeftoverOfAnInterruptedCreateIsNotCleanedUp(t *testing.T) {
	cloud := NewCloud()
	folder := t.TempDir()
	state := []byte(`{"version":1,"phase":"creating"}`)
	if err := os.WriteFile(filepath.Join(folder, machine.JournalFile), state, 0o600); err != nil {
		t.Fatal(err)
	}
	theirs := cloud.AddInstance("one", machine.StateRunning)
	engine := &machine.Engine{Driver: cloud.Driver("one"), MachineID: "one", Folder: folder}
	if err := engine.Create(t.Context()); err == nil {
		t.Fatal("create succeeded over a machine it could not confirm as its own")
	}
	if !slices.Contains(cloud.Billable(), theirs) {
		t.Fatal("create removed a machine without a mark")
	}
}

func TestCleanupWithBothItsOwnAndAnotherMachinePresent(t *testing.T) {
	cloud := NewCloud()
	var theirs string
	cloud.OnStep(StepAttachVolume, func() {
		theirs = cloud.AddInstance("one", machine.StateRunning)
		cloud.Fail(StepAttachVolume)
	})
	engine := &machine.Engine{Driver: cloud.Driver("one"), MachineID: "one", Folder: t.TempDir()}
	if err := engine.Create(t.Context()); err == nil {
		t.Fatal("create succeeded although the attach failed")
	}
	if left := cloud.Billable(); !slices.Equal(left, []string{theirs}) {
		t.Fatalf("left %v, want only the other machine %s", left, theirs)
	}
}
