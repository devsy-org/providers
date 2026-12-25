package machinetest_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/devsy-org/providers/lib/machine/machinetest"
)

func fastEngine(cloud *machinetest.Cloud, folder string) *machine.Engine {
	const id = "m"
	return &machine.Engine{
		Driver:    cloud.Driver(id),
		MachineID: id,
		Folder:    folder,
		Backoff:   machine.Backoff{Initial: time.Millisecond, Max: 2 * time.Millisecond},
	}
}

func TestInterruptedCreateLeavesNothing(t *testing.T) {
	for _, step := range []string{machinetest.StepRunInstance, machinetest.StepAttachVolume} {
		t.Run(step, func(t *testing.T) {
			cloud := machinetest.NewCloud()
			ctx, cancel := context.WithCancel(t.Context())
			cloud.OnStep(step, cancel)
			err := fastEngine(cloud, t.TempDir()).Create(ctx)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("create returned %v, want context.Canceled", err)
			}
			if left := cloud.Billable(); len(left) > 0 {
				t.Fatalf("interrupted create left %v", left)
			}
		})
	}
}

func TestFailedCleanupIsReportedAndFinishedByDelete(t *testing.T) {
	cloud := machinetest.NewCloud()
	folder := t.TempDir()
	cloud.Fail(machinetest.StepAttachVolume)
	cloud.FailTimes(machinetest.StepDeleteInstance, 1)
	err := fastEngine(cloud, folder).Create(t.Context())
	if !errors.Is(err, machine.ErrCleanupIncomplete) || !errors.Is(err, machinetest.ErrInjected) {
		t.Fatalf("create returned %v, want the cause and ErrCleanupIncomplete", err)
	}
	if len(cloud.Billable()) == 0 {
		t.Fatal("test expected leftovers after a failed cleanup")
	}
	requireCreatingJournal(t, folder)
	if err := fastEngine(cloud, folder).Delete(t.Context()); err != nil {
		t.Fatal(err)
	}
	if left := cloud.Billable(); len(left) > 0 {
		t.Fatalf("delete left %v", left)
	}
}

func TestDeleteWithoutStateFolderRemovesOnlyThisMachine(t *testing.T) {
	cloud := machinetest.NewCloud()
	cloud.AddInstance("m", machine.StateRunning)
	other := cloud.AddInstance("other", machine.StateRunning)
	if err := fastEngine(cloud, "").Delete(t.Context()); err != nil {
		t.Fatal(err)
	}
	if left := cloud.Billable(); len(left) != 1 || left[0] != other {
		t.Fatalf("billable after delete = %v, want only %s", left, other)
	}
}

func TestDeleteDoesNotGuessBetweenLooseVolumes(t *testing.T) {
	cloud := machinetest.NewCloud()
	cloud.AddVolume("m")
	cloud.AddVolume("m")
	before := cloud.Billable()
	err := fastEngine(cloud, t.TempDir()).Delete(t.Context())
	if !errors.Is(err, machine.ErrAmbiguous) {
		t.Fatalf("delete returned %v, want ErrAmbiguous", err)
	}
	if after := cloud.Billable(); !slices.Equal(before, after) {
		t.Fatalf("refused delete changed what exists: before %v, after %v", before, after)
	}
}

func TestFailedDeleteOfReleasedMachineDoesNotMarkItForReplacement(t *testing.T) {
	cloud := machinetest.NewCloud()
	folder := t.TempDir()
	id := cloud.AddInstance("m", machine.StateRunning)
	cloud.Fail(machinetest.StepDeleteInstance)
	if err := fastEngine(cloud, folder).Delete(t.Context()); err == nil {
		t.Fatal("delete succeeded although the cloud refused")
	}
	if err := fastEngine(cloud, folder).Create(t.Context()); !errors.Is(err, machine.ErrExists) {
		t.Fatalf("create returned %v, want ErrExists", err)
	}
	if left := cloud.Billable(); len(left) != 1 || left[0] != id {
		t.Fatalf("create after a failed delete replaced the machine: %v, want %s", left, id)
	}
}

func TestWaitsEndAtTheirDeadline(t *testing.T) {
	cloud := machinetest.NewCloud()
	cloud.Settle = 1 << 30
	engine := fastEngine(cloud, t.TempDir())
	engine.Timeouts = machine.Timeouts{
		Create:  50 * time.Millisecond,
		Cleanup: time.Second,
		Delete:  50 * time.Millisecond,
	}
	start := time.Now()
	err := engine.Create(t.Context())
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("create returned %v, want a timeout", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("create took %s", time.Since(start))
	}
}

type exitError struct{ code int }

func (e exitError) Error() string   { return "exit" }
func (e exitError) ExitStatus() int { return e.code }

func TestExitCodeComesFromTheRemoteCommand(t *testing.T) {
	code, ok := machine.ExitCode(errors.Join(errors.New("wrapped"), exitError{code: 3}))
	if !ok || code != 3 {
		t.Fatalf("ExitCode = %d, %v", code, ok)
	}
	if _, ok := machine.ExitCode(errors.New("plain")); ok {
		t.Fatal("a plain error has no exit code")
	}
}

func requireCreatingJournal(t *testing.T, folder string) {
	t.Helper()
	journal, err := machine.LoadJournal(folder)
	if err != nil || journal.Phase != machine.PhaseCreating || len(journal.Resources) == 0 {
		t.Fatalf("journal after failed cleanup = %+v, %v", journal, err)
	}
}

func TestFailedCreateKeepsWhatItDidNotMake(t *testing.T) {
	cloud := machinetest.NewCloud()
	folder := t.TempDir()
	cloud.AddVolume("m")
	before := cloud.Billable()
	cloud.Fail(machinetest.StepRunInstance)
	if err := fastEngine(cloud, folder).Create(t.Context()); err == nil {
		t.Fatal("create succeeded although the instance failed")
	}
	if after := cloud.Billable(); !slices.Equal(before, after) {
		t.Fatalf("failed create changed what was there: before %v, after %v", before, after)
	}
	if err := fastEngine(cloud, folder).Delete(t.Context()); err != nil {
		t.Fatal(err)
	}
	if left := cloud.Billable(); len(left) > 0 {
		t.Fatalf("delete left %v", left)
	}
}

func TestASecondCommandWaitsForTheCreateInProgress(t *testing.T) {
	cloud := machinetest.NewCloud()
	folder := t.TempDir()
	cloud.OnStep(machinetest.StepRunInstance, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		for _, run := range []func(context.Context) error{
			fastEngine(cloud, folder).Create,
			fastEngine(cloud, folder).Delete,
		} {
			if err := run(ctx); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("overlapping command returned %v, want to wait", err)
			}
		}
	})
	if err := fastEngine(cloud, folder).Create(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := fastEngine(cloud, folder).Delete(t.Context()); err != nil {
		t.Fatal(err)
	}
}
