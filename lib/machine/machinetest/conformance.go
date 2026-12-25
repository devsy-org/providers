package machinetest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/devsy-org/providers/lib/machine"
)

type Faults struct {
	CreateSteps []string
	DeleteSteps []string
	FindStep    string
	Fail        func(step string)
	Interrupt   func(step string, cancel func())
	LoseReply   func(step string)
	Clear       func()
}

type Harness struct {
	Engine        func(t *testing.T, machineID, folder string) *machine.Engine
	Billable      func(t *testing.T) []string
	Legacy        func(t *testing.T, machineID string)
	Duplicate     func(t *testing.T, machineID string)
	UniqueNames   bool
	Faults        *Faults
	StartReplaces bool
	Timeout       time.Duration
}

var machineSeq atomic.Int64

type run struct {
	t        *testing.T
	h        Harness
	id       string
	folder   string
	baseline []string
}

func newRun(t *testing.T, h Harness) *run {
	t.Helper()
	id := fmt.Sprintf("conf-%d-%d", time.Now().UnixNano()%1_000_000, machineSeq.Add(1))
	r := &run{t: t, h: h, id: id, folder: t.TempDir(), baseline: h.Billable(t)}
	t.Cleanup(func() {
		if h.Faults != nil && h.Faults.Clear != nil {
			h.Faults.Clear()
		}
		ctx, cancel := context.WithTimeout(context.Background(), r.timeout())
		defer cancel()
		_ = r.engine().Delete(ctx)
	})
	return r
}

func (r *run) timeout() time.Duration {
	if r.h.Timeout > 0 {
		return r.h.Timeout
	}
	return time.Minute
}

func (r *run) engine() *machine.Engine {
	return r.h.Engine(r.t, r.id, r.folder)
}

func (r *run) ctx() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout())
	r.t.Cleanup(cancel)
	return ctx
}

func (r *run) added() []string {
	r.t.Helper()
	var out []string
	for _, id := range r.h.Billable(r.t) {
		if !slices.Contains(r.baseline, id) {
			out = append(out, id)
		}
	}
	return out
}

func (r *run) must(what string, err error) {
	r.t.Helper()
	if err != nil {
		r.t.Fatalf("%s: %v", what, err)
	}
}

func (r *run) status(want machine.Status) {
	r.t.Helper()
	got, err := r.engine().Status(r.ctx())
	if err != nil {
		r.t.Fatalf("status: %v", err)
	}
	if got != want {
		r.t.Fatalf("status = %s, want %s", got, want)
	}
}

func (r *run) nothingLeft() {
	r.t.Helper()
	if left := r.added(); len(left) > 0 {
		r.t.Fatalf("billable resources left behind: %v", left)
	}
}

func Conformance(t *testing.T, h Harness) {
	t.Helper()
	if h.Duplicate == nil && !h.UniqueNames {
		t.Fatal("set Duplicate, or UniqueNames if the cloud refuses a second machine of one name")
	}
	tests := []struct {
		name string
		fn   func(r *run)
	}{
		{"CreateThenRunning", createThenRunning},
		{"CreateTwiceMakesOneMachine", createTwice},
		{"StopAndStartAreRepeatable", stopStart},
		{"StopAndStartFailWithoutMachine", stopStartMissing},
		{"DeleteRemovesEverything", deleteRemovesEverything},
		{"DeleteTwiceAndNeverCreated", deleteTwice},
		{"DeleteStoppedMachine", deleteStopped},
		{"MachinesDoNotTouchEachOther", isolation},
		{"DeleteLeavesSimilarNamesAlone", similarNames},
		{"OverlappingCreatesMakeOneMachine", overlappingCreates},
		{"DeleteDuringCreateLeavesNothing", deleteDuringCreate},
		{"LeftoversListsTheMachine", leftovers},
		{"CancelledContextStopsWork", cancelled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { tc.fn(newRun(t, h)) })
	}
	if h.Legacy != nil {
		t.Run("MachineFromEarlierReleaseStillWorks", func(t *testing.T) { legacy(newRun(t, h)) })
	}
	if h.Duplicate != nil {
		t.Run(
			"DeleteRefusesToGuessBetweenDuplicates",
			func(t *testing.T) { duplicates(newRun(t, h)) },
		)
	}
	if h.Faults != nil {
		faultConformance(t, h)
	}
}

func faultConformance(t *testing.T, h Harness) {
	t.Helper()
	for _, step := range h.Faults.CreateSteps {
		t.Run("CreateFailingAt/"+step, func(t *testing.T) { createFails(newRun(t, h), step) })
		for _, del := range h.Faults.DeleteSteps {
			t.Run("CreateFailingAt/"+step+"/CleanupFailingAt/"+del, func(t *testing.T) {
				createAndCleanupFail(newRun(t, h), step, del)
			})
		}
		if h.Faults.LoseReply != nil {
			t.Run(
				"CreateLosingTheReplyAt/"+step,
				func(t *testing.T) { createLosesReply(newRun(t, h), step) },
			)
		}
		if h.Faults.Interrupt != nil {
			t.Run(
				"CreateInterruptedAt/"+step,
				func(t *testing.T) { createInterrupted(newRun(t, h), step) },
			)
			t.Run(
				"CreateFailingAt/"+step+"/BesideAnotherComputersMachine",
				func(t *testing.T) { createBesideAnother(newRun(t, h), step) },
			)
		}
	}
	if h.Faults.FindStep != "" {
		t.Run("StatusReportsLookupErrors", func(t *testing.T) { statusError(newRun(t, h)) })
		t.Run(
			"DeleteStopsWhenTheLookupFails",
			func(t *testing.T) { deleteLookupFails(newRun(t, h)) },
		)
	}
}

func createThenRunning(r *run) {
	r.status(machine.StatusNotFound)
	r.must("create", r.engine().Create(r.ctx()))
	r.status(machine.StatusRunning)
	if len(r.added()) == 0 {
		r.t.Fatal(
			"create made nothing the harness can see; Billable is not looking at the simulator",
		)
	}
}

func createTwice(r *run) {
	r.must("create", r.engine().Create(r.ctx()))
	first := r.added()
	r.must("second create", r.engine().Create(r.ctx()))
	if second := r.added(); !slices.Equal(first, second) {
		r.t.Fatalf("second create changed what exists: before %v, after %v", first, second)
	}
	r.status(machine.StatusRunning)
	r.must("stop", r.engine().Stop(r.ctx()))
	r.must("create on a stopped machine", r.engine().Create(r.ctx()))
	r.status(machine.StatusRunning)
	third := r.added()
	if r.h.StartReplaces && len(first) == len(third) {
		third = first
	}
	if !slices.Equal(first, third) {
		r.t.Fatalf(
			"create on a stopped machine changed what exists: before %v, after %v",
			first,
			third,
		)
	}
	r.must("delete", r.engine().Delete(r.ctx()))
	r.status(machine.StatusNotFound)
	r.nothingLeft()
}

func stopStart(r *run) {
	r.must("create", r.engine().Create(r.ctx()))
	r.must("stop", r.engine().Stop(r.ctx()))
	r.status(machine.StatusStopped)
	r.must("second stop", r.engine().Stop(r.ctx()))
	r.status(machine.StatusStopped)
	r.must("start", r.engine().Start(r.ctx()))
	r.status(machine.StatusRunning)
	r.must("second start", r.engine().Start(r.ctx()))
	r.status(machine.StatusRunning)
}

func stopStartMissing(r *run) {
	if err := r.engine().Stop(r.ctx()); !errors.Is(err, machine.ErrNotFound) {
		r.t.Fatalf("stop without a machine: got %v, want ErrNotFound", err)
	}
	if err := r.engine().Start(r.ctx()); !errors.Is(err, machine.ErrNotFound) {
		r.t.Fatalf("start without a machine: got %v, want ErrNotFound", err)
	}
	r.nothingLeft()
}

func deleteRemovesEverything(r *run) {
	r.must("create", r.engine().Create(r.ctx()))
	r.must("delete", r.engine().Delete(r.ctx()))
	r.status(machine.StatusNotFound)
	r.nothingLeft()
}

func deleteTwice(r *run) {
	r.must("delete of a machine never created", r.engine().Delete(r.ctx()))
	r.must("create", r.engine().Create(r.ctx()))
	r.must("delete", r.engine().Delete(r.ctx()))
	r.must("second delete", r.engine().Delete(r.ctx()))
	r.status(machine.StatusNotFound)
	r.nothingLeft()
}

func deleteStopped(r *run) {
	r.must("create", r.engine().Create(r.ctx()))
	r.must("stop", r.engine().Stop(r.ctx()))
	r.must("delete", r.engine().Delete(r.ctx()))
	r.status(machine.StatusNotFound)
	r.nothingLeft()
}

func isolation(r *run) {
	other := newRun(r.t, r.h)
	r.must("create", r.engine().Create(r.ctx()))
	mine := r.added()
	r.must("create other", other.engine().Create(other.ctx()))
	r.must("delete other", other.engine().Delete(other.ctx()))
	r.status(machine.StatusRunning)
	if now := r.added(); !slices.Equal(mine, now) {
		r.t.Fatalf("deleting another machine changed this one: before %v, after %v", mine, now)
	}
}

func leftovers(r *run) {
	if _, ok := r.engine().Driver.(machine.Lister); !ok {
		r.t.Skip("provider cannot list its machines")
	}
	r.must("create", r.engine().Create(r.ctx()))
	var out bytes.Buffer
	r.must("leftovers", r.engine().Leftovers(r.ctx(), &out))
	var owned []machine.Owned
	r.must("decode leftovers", json.Unmarshal(out.Bytes(), &owned))
	found := slices.ContainsFunc(owned, func(o machine.Owned) bool {
		return strings.HasSuffix(o.MachineID, r.id)
	})
	if !found {
		r.t.Fatalf("leftovers does not list machine %s: %s", r.id, out.String())
	}
	r.must("delete", r.engine().Delete(r.ctx()))
	out.Reset()
	r.must("leftovers", r.engine().Leftovers(r.ctx(), &out))
	owned = nil
	r.must("decode leftovers", json.Unmarshal(out.Bytes(), &owned))
	if slices.ContainsFunc(
		owned,
		func(o machine.Owned) bool { return strings.HasSuffix(o.MachineID, r.id) },
	) {
		r.t.Fatalf("leftovers still lists deleted machine %s: %s", r.id, out.String())
	}
}

func cancelled(r *run) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := r.engine().Create(ctx); err == nil {
		r.t.Fatal("create with a cancelled context succeeded")
	}
	r.must("delete", r.engine().Delete(r.ctx()))
	r.nothingLeft()
}

func legacy(r *run) {
	r.h.Legacy(r.t, r.id)
	r.status(machine.StatusRunning)
	before := r.added()
	if err := r.engine().Create(r.ctx()); !errors.Is(err, machine.ErrExists) {
		r.t.Fatalf(
			"create over a machine this folder did not make returned %v, want ErrExists",
			err,
		)
	}
	if after := r.added(); !slices.Equal(before, after) {
		r.t.Fatalf("create changed a machine it did not make: before %v, after %v", before, after)
	}
	r.status(machine.StatusRunning)
	r.must("stop", r.engine().Stop(r.ctx()))
	r.status(machine.StatusStopped)
	r.must("start", r.engine().Start(r.ctx()))
	r.status(machine.StatusRunning)
	r.must("delete", r.engine().Delete(r.ctx()))
	r.status(machine.StatusNotFound)
	r.nothingLeft()
}

func duplicates(r *run) {
	r.h.Legacy(r.t, r.id)
	r.h.Duplicate(r.t, r.id)
	before := r.added()
	if len(before) < 2 {
		r.t.Fatalf("harness made %d billable resources, want at least 2", len(before))
	}
	if err := r.engine().Delete(r.ctx()); !errors.Is(err, machine.ErrAmbiguous) {
		r.t.Fatalf("delete with two machines of one name returned %v, want ErrAmbiguous", err)
	}
	if after := r.added(); !slices.Equal(before, after) {
		r.t.Fatalf("refused delete changed what exists: before %v, after %v", before, after)
	}
}

func similarNames(r *run) {
	other := newRun(r.t, r.h)
	other.id = r.id + "-2"
	r.must("create", r.engine().Create(r.ctx()))
	mine := r.added()
	r.must("create the similar name", other.engine().Create(other.ctx()))
	r.must("delete", r.engine().Delete(r.ctx()))
	other.status(machine.StatusRunning)
	if left := r.added(); len(left) != len(mine) {
		r.t.Fatalf(
			"deleting one of two similar names left %v, want the other's %d",
			left,
			len(mine),
		)
	}
}

func alongsideCreate(r *run, second func(ctx context.Context, engine *machine.Engine) error) {
	first, other := r.engine(), r.engine()
	ctx, otherCtx := r.ctx(), r.ctx()
	done := make(chan error, 1)
	start := func() { go func() { done <- second(otherCtx, other) }() }
	if f := r.h.Faults; f != nil && f.Interrupt != nil && len(f.CreateSteps) > 0 {
		f.Interrupt(f.CreateSteps[0], func() {
			start()
			time.Sleep(100 * time.Millisecond)
		})
	} else {
		start()
	}
	firstErr := first.Create(ctx)
	r.must("overlapping command", <-done)
	r.must("create", firstErr)
}

func overlappingCreates(r *run) {
	reference := newRun(r.t, r.h)
	r.must("create", reference.engine().Create(reference.ctx()))
	want := len(reference.added())
	r.must("delete", reference.engine().Delete(reference.ctx()))
	alongsideCreate(r, func(ctx context.Context, e *machine.Engine) error { return e.Create(ctx) })
	r.status(machine.StatusRunning)
	if got := r.added(); len(got) != want {
		r.t.Fatalf("two creates at once made %v, want the %d resources of one machine", got, want)
	}
	r.must("delete", r.engine().Delete(r.ctx()))
	r.nothingLeft()
}

func deleteDuringCreate(r *run) {
	alongsideCreate(r, func(ctx context.Context, e *machine.Engine) error { return e.Delete(ctx) })
	r.must("delete", r.engine().Delete(r.ctx()))
	r.status(machine.StatusNotFound)
	r.nothingLeft()
}

func deleteLookupFails(r *run) {
	r.must("create", r.engine().Create(r.ctx()))
	before := r.added()
	for range 10 {
		r.h.Faults.Fail(r.h.Faults.FindStep)
	}
	if err := r.engine().Delete(r.ctx()); err == nil {
		r.t.Fatal("delete succeeded although the lookup failed")
	}
	r.h.Faults.Clear()
	if after := r.added(); !slices.Equal(before, after) {
		r.t.Fatalf("delete removed something without a lookup: before %v, after %v", before, after)
	}
}

func createFails(r *run, step string) {
	r.h.Faults.Fail(step)
	if err := r.engine().Create(r.ctx()); err == nil {
		r.t.Fatalf("create succeeded although %s failed", step)
	}
	r.nothingLeft()
	r.status(machine.StatusNotFound)
	r.must("create after a failed create", r.engine().Create(r.ctx()))
	r.status(machine.StatusRunning)
	r.must("delete", r.engine().Delete(r.ctx()))
	r.nothingLeft()
}

func createAndCleanupFail(r *run, step, cleanupStep string) {
	r.h.Faults.Fail(step)
	r.h.Faults.Fail(cleanupStep)
	if err := r.engine().Create(r.ctx()); err == nil {
		r.t.Fatalf("create succeeded although %s failed", step)
	}
	r.h.Faults.Clear()
	r.must("delete after a failed cleanup", r.engine().Delete(r.ctx()))
	r.nothingLeft()
	r.status(machine.StatusNotFound)

	r.h.Faults.Fail(step)
	r.h.Faults.Fail(cleanupStep)
	if err := r.engine().Create(r.ctx()); err == nil {
		r.t.Fatalf("create succeeded although %s failed", step)
	}
	r.h.Faults.Clear()
	r.must("create after a failed cleanup", r.engine().Create(r.ctx()))
	r.status(machine.StatusRunning)
	r.must("delete", r.engine().Delete(r.ctx()))
	r.nothingLeft()
}

func statusError(r *run) {
	r.must("create", r.engine().Create(r.ctx()))
	r.h.Faults.Fail(r.h.Faults.FindStep)
	status, err := r.engine().Status(r.ctx())
	if err == nil {
		r.t.Fatalf(
			"status returned %s although the lookup failed; a failed lookup must be an error",
			status,
		)
	}
	r.status(machine.StatusRunning)
}

func createInterrupted(r *run, step string) {
	ctx, cancel := context.WithCancel(r.ctx())
	defer cancel()
	r.h.Faults.Interrupt(step, cancel)
	if err := r.engine().Create(ctx); !errors.Is(err, context.Canceled) {
		r.t.Fatalf("create interrupted at %s returned %v, want context.Canceled", step, err)
	}
	r.h.Faults.Clear()
	r.nothingLeft()
	r.status(machine.StatusNotFound)
	r.must("create after an interrupted create", r.engine().Create(r.ctx()))
	r.status(machine.StatusRunning)
}

func createBesideAnother(r *run, step string) {
	if _, ok := r.engine().Driver.(machine.Marker); !ok {
		r.t.Skip("provider does not mark what a create makes")
	}
	other := r.h.Engine(r.t, r.id, r.t.TempDir())
	ctx, otherCtx := r.ctx(), r.ctx()
	var theirs []string
	r.h.Faults.Interrupt(step, func() {
		before := r.added()
		_ = other.Create(otherCtx)
		for _, id := range r.added() {
			if !slices.Contains(before, id) {
				theirs = append(theirs, id)
			}
		}
		r.h.Faults.Fail(step)
	})
	if err := r.engine().Create(ctx); err == nil {
		r.t.Fatalf("create succeeded although %s failed", step)
	}
	r.stillThere("the failed create", theirs)
	r.must("delete", r.engine().Delete(r.ctx()))
	r.stillThere("delete", theirs)
	r.must("delete from the other computer", other.Delete(r.ctx()))
	r.must("delete again", r.engine().Delete(r.ctx()))
	r.nothingLeft()
}

func (r *run) stillThere(after string, want []string) {
	r.t.Helper()
	now := r.added()
	for _, id := range want {
		if !slices.Contains(now, id) {
			r.t.Fatalf("%s removed %s, which another computer made", after, id)
		}
	}
}

func createLosesReply(r *run, step string) {
	r.h.Faults.LoseReply(step)
	if err := r.engine().Create(r.ctx()); err == nil {
		r.t.Fatalf("create succeeded although the reply to %s was lost", step)
	}
	r.h.Faults.Clear()
	r.nothingLeft()
	r.status(machine.StatusNotFound)
}
