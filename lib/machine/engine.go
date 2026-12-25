package machine

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

type Engine struct {
	Driver    Driver
	MachineID string
	Folder    string
	Timeouts  Timeouts
	Backoff   Backoff
	NoWait    bool
	Logf      func(format string, args ...any)
	Warnf     func(format string, args ...any)
}

func (e *Engine) Status(ctx context.Context) (Status, error) {
	instances, err := e.live(ctx)
	if err != nil {
		return "", err
	}
	if len(instances) == 0 {
		return StatusNotFound, nil
	}
	switch instances[0].State {
	case StateRunning:
		return StatusRunning, nil
	case StateStopped:
		return StatusStopped, nil
	case StateStarting, StateStopping, StateDeleting:
		return StatusBusy, nil
	}
	return StatusBusy, nil
}

func (e *Engine) Create(ctx context.Context) error {
	timeouts := e.Timeouts.withDefaults()
	unlock, err := e.lock(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	journal, err := LoadJournal(e.Folder)
	if err != nil {
		return err
	}
	found, err := e.find(ctx)
	if err != nil {
		return err
	}
	if found, err = e.removeEarlier(ctx, found, journal); err != nil {
		return err
	}
	if existing := live(found); len(existing) > 0 {
		if !journal.knows(existing[0].ID) {
			return fmt.Errorf(
				"create machine %s: %w as %s, and it was not created from this machine folder; "+
					"delete it first or use another name",
				e.MachineID, ErrExists, existing[0].ID,
			)
		}
		e.logf("machine %s already exists as %s, using it", e.MachineID, existing[0].ID)
		return e.ensureRunning(ctx, timeouts.Create)
	}
	return e.createNew(ctx, timeouts.Create)
}

func (e *Engine) Delete(ctx context.Context) error {
	unlock, err := e.lock(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	journal, journalErr := LoadJournal(e.Folder)
	if journalErr != nil {
		e.logf("ignoring unreadable machine state: %v", journalErr)
		journal = Journal{}
	}
	found, err := e.find(ctx)
	if err != nil {
		return err
	}
	journal.Keep = nil
	if _, err := e.remove(ctx, found, journal); err != nil {
		return fmt.Errorf("delete machine %s: %w", e.MachineID, err)
	}
	return nil
}

func (e *Engine) Stop(ctx context.Context) error {
	instances, err := e.live(ctx)
	if err != nil {
		return err
	}
	if len(instances) == 0 {
		return fmt.Errorf("stop machine %s: %w", e.MachineID, ErrNotFound)
	}
	if err := e.stopAll(ctx, instances); err != nil || e.NoWait {
		return err
	}
	return e.waitFor(
		ctx,
		"machine "+e.MachineID+" to stop",
		e.Timeouts.withDefaults().Stop,
		e.allStopped,
	)
}

func (e *Engine) Start(ctx context.Context) error {
	instances, err := e.live(ctx)
	if err != nil {
		return err
	}
	if len(instances) == 0 {
		return fmt.Errorf("start machine %s: %w", e.MachineID, ErrNotFound)
	}
	return e.ensureRunning(ctx, e.Timeouts.withDefaults().Start)
}

func (e *Engine) Leftovers(ctx context.Context, out io.Writer) error {
	lister, ok := e.Driver.(Lister)
	if !ok {
		return errors.New("this provider cannot list its machines")
	}
	owned, err := lister.List(ctx)
	if err != nil {
		return fmt.Errorf("list machines: %w", err)
	}
	if owned == nil {
		owned = []Owned{}
	}
	slices.SortFunc(owned, func(a, b Owned) int {
		return cmp.Or(strings.Compare(a.MachineID, b.MachineID), strings.Compare(a.ID, b.ID))
	})
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(owned)
}

func (e *Engine) markForCreate() (string, error) {
	if _, marks := e.Driver.(Marker); !marks {
		return "", nil
	}
	return newAttempt()
}

func (e *Engine) forget(journal Journal) error {
	if journal.Attempt == "" {
		return removeJournal(e.Folder)
	}
	return saveJournal(e.Folder, Journal{Phase: PhaseCreating, Attempt: journal.Attempt})
}

func (e *Engine) canTellApart(journal Journal) bool {
	_, marks := e.Driver.(Marker)
	return !marks || journal.Attempt != ""
}

func (e *Engine) removeEarlier(
	ctx context.Context,
	found []Instance,
	journal Journal,
) ([]Instance, error) {
	if journal.Phase != PhaseCreating || !e.canTellApart(journal) {
		return found, nil
	}
	e.logf("removing what an earlier failed create of %s left behind", e.MachineID)
	others, err := e.remove(ctx, found, journal)
	if err != nil {
		return nil, fmt.Errorf("remove what an earlier failed create left behind: %w", err)
	}
	if len(others) == 0 {
		return nil, nil
	}
	return e.find(ctx)
}

func (e *Engine) warnf(format string, args ...any) {
	if e.Warnf != nil {
		e.Warnf(format, args...)
	}
}

func (e *Engine) logf(format string, args ...any) {
	if e.Logf != nil {
		e.Logf(format, args...)
	}
}

func (e *Engine) retryable(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if c, ok := e.Driver.(RetryClassifier); ok {
		return c.Retryable(err)
	}
	return false
}

func (e *Engine) retry(ctx context.Context, fn func(ctx context.Context) error) error {
	return Retry(ctx, RetrySpec{Attempts: 4, Backoff: e.Backoff, Retryable: e.retryable}, fn)
}

func (e *Engine) find(ctx context.Context) ([]Instance, error) {
	var found []Instance
	err := e.retry(ctx, func(ctx context.Context) error {
		var err error
		found, err = e.Driver.Find(ctx)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("look up machine %s: %w", e.MachineID, err)
	}
	slices.SortStableFunc(found, func(a, b Instance) int {
		return cmp.Or(b.Created.Compare(a.Created), cmp.Compare(a.ID, b.ID))
	})
	return found, nil
}

func (e *Engine) live(ctx context.Context) ([]Instance, error) {
	found, err := e.find(ctx)
	if err != nil {
		return nil, err
	}
	return live(found), nil
}

func (e *Engine) createNew(ctx context.Context, timeout time.Duration) error {
	existing, err := e.withStrays(ctx, nil)
	if err != nil {
		return err
	}
	journal := Journal{Phase: PhaseCreating, Keep: existing}
	if journal.Attempt, err = e.markForCreate(); err != nil {
		return err
	}
	tx := &Tx{folder: e.Folder, journal: journal}
	if err := saveJournal(e.Folder, tx.journal); err != nil {
		return err
	}
	createCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	err = e.Driver.Create(createCtx, tx)
	if err == nil {
		err = e.finishCreate(createCtx, tx.journal, timeout)
	}
	if err == nil {
		return nil
	}
	if ctx.Err() == nil && errors.Is(createCtx.Err(), context.DeadlineExceeded) {
		err = fmt.Errorf("timed out after %s: %w", timeout, err)
	}
	return e.rollback(ctx, tx, fmt.Errorf("create machine %s: %w", e.MachineID, err))
}

func (e *Engine) finishCreate(ctx context.Context, journal Journal, timeout time.Duration) error {
	if !e.NoWait {
		what := "machine " + e.MachineID + " to run"
		if err := e.waitFor(ctx, what, timeout, firstRunning); err != nil {
			return err
		}
	}
	journal.Phase, journal.Keep = PhaseReady, nil
	return saveJournal(e.Folder, journal)
}

func (e *Engine) rollback(ctx context.Context, tx *Tx, cause error) error {
	if errors.Is(cause, ErrExists) && len(tx.journal.Resources) == 0 {
		return errors.Join(cause, e.forget(tx.journal))
	}
	timeouts := e.Timeouts.withDefaults()
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeouts.Cleanup)
	defer cancel()
	e.logf("create failed, removing what was made for %s", e.MachineID)

	found, findErr := e.find(cleanupCtx)
	if findErr != nil {
		found = nil
	}
	others, removeErr := e.remove(cleanupCtx, found, tx.journal)
	if err := errors.Join(findErr, removeErr); err != nil {
		return fmt.Errorf("%w\n%w: %w", cause, ErrCleanupIncomplete, err)
	}
	if len(others) > 0 {
		return fmt.Errorf("%w\n%s", cause, leftAlone(others))
	}
	return cause
}

func (e *Engine) remove(ctx context.Context, found []Instance, journal Journal) ([]string, error) {
	timeout := e.Timeouts.withDefaults().Delete
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if err := e.refuseAmbiguous(ctx, found, journal); err != nil {
		return nil, err
	}
	targets, others := targetsFor(found, journal)
	refused, errs := e.deleteInstances(ctx, targets)
	others = append(others, refused...)
	kept, strayErr := e.withStrays(ctx, journal.others())
	kept = slices.DeleteFunc(
		kept,
		func(r Resource) bool { return slices.Contains(journal.Keep, r) },
	)
	if strayErr != nil {
		errs = append(errs, strayErr)
	}
	if len(errs) == 0 {
		var skipped []string
		kept, skipped, errs = e.deleteUnambiguous(ctx, kept, journal)
		others = append(others, skipped...)
	}

	if len(errs) == 0 && !e.NoWait {
		if err := e.waitFor(
			ctx,
			"machine "+e.MachineID+" to be deleted",
			timeout,
			noneLeft(journal.Attempt),
		); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) == 0 {
		return others, e.finishRemove(journal, others)
	}
	return others, errors.Join(append(errs, e.keepJournal(journal, kept))...)
}

func (e *Engine) finishRemove(journal Journal, others []string) error {
	if len(others) == 0 {
		return removeJournal(e.Folder)
	}
	e.warnf("%s", leftAlone(others))
	return saveJournal(e.Folder, Journal{Phase: PhaseCreating, Attempt: journal.Attempt})
}

func (e *Engine) withStrays(ctx context.Context, resources []Resource) ([]Resource, error) {
	finder, ok := e.Driver.(StrayFinder)
	if !ok {
		return resources, nil
	}
	var strays []Resource
	err := e.retry(ctx, func(ctx context.Context) error {
		var err error
		strays, err = finder.Strays(ctx)
		return err
	})
	if err != nil {
		return resources, fmt.Errorf("look for loose resources of machine %s: %w", e.MachineID, err)
	}
	for _, stray := range strays {
		if !slices.Contains(resources, stray) {
			resources = append(resources, stray)
		}
	}
	return resources, nil
}

func (e *Engine) keepJournal(journal Journal, kept []Resource) error {
	left := Journal{
		Phase:     journal.Phase,
		Attempt:   journal.Attempt,
		Resources: kept,
		Keep:      journal.Keep,
	}
	for _, id := range journal.instanceIDs() {
		left.Resources = append(left.Resources, Resource{Kind: KindInstance, ID: id})
	}
	if journal.Phase == "" && len(left.Resources) == 0 {
		return nil
	}
	return saveJournal(e.Folder, left)
}

func (e *Engine) deleteInstances(
	ctx context.Context,
	targets []Instance,
) (others []string, errs []error) {
	for _, inst := range targets {
		if inst.State == StateDeleting {
			continue
		}
		e.logf("deleting %s of machine %s", inst.ID, e.MachineID)
		err := e.retry(ctx, func(ctx context.Context) error { return e.Driver.Delete(ctx, inst) })
		switch {
		case errors.Is(err, ErrNotMine):
			others = append(others, KindInstance+" "+inst.ID)
		case err != nil:
			errs = append(errs, fmt.Errorf("delete %s: %w", inst.ID, err))
		}
	}
	return others, errs
}

func (e *Engine) deleteResources(
	ctx context.Context,
	resources []Resource,
	attempt string,
) (kept []Resource, others []string, errs []error) {
	for _, res := range slices.Backward(resources) {
		if len(errs) > 0 {
			kept = append(kept, res)
			continue
		}
		marked := res
		marked.Attempt = attempt
		switch err := e.deleteResource(ctx, marked); {
		case errors.Is(err, ErrNotMine):
			others = append(others, res.Kind+" "+res.ID)
		case err != nil:
			errs = append(errs, err)
			kept = append(kept, res)
		}
	}
	slices.Reverse(kept)
	return kept, others, errs
}

func (e *Engine) deleteResource(ctx context.Context, res Resource) error {
	deleter, ok := e.Driver.(ResourceDeleter)
	if !ok {
		return fmt.Errorf("cannot delete %s %s: provider has no way to remove it", res.Kind, res.ID)
	}
	e.logf("deleting %s %s of machine %s", res.Kind, res.ID, e.MachineID)
	err := e.retry(ctx, func(ctx context.Context) error { return deleter.DeleteResource(ctx, res) })
	if err != nil {
		return fmt.Errorf("delete %s %s: %w", res.Kind, res.ID, err)
	}
	return nil
}

func (e *Engine) ensureRunning(ctx context.Context, timeout time.Duration) error {
	requested := map[string]bool{}
	spec := WaitSpec{
		What:    "machine " + e.MachineID + " to run",
		Timeout: timeout,
		Backoff: e.Backoff,
	}
	return Wait(ctx, spec,
		func(ctx context.Context) (bool, error) {
			instances, err := e.live(ctx)
			if err != nil {
				return false, err
			}
			if len(instances) == 0 {
				return false, fmt.Errorf(
					"machine %s disappeared while starting: %w",
					e.MachineID,
					ErrNotFound,
				)
			}
			inst := instances[0]
			if inst.State == StateRunning {
				return true, nil
			}
			if inst.State != StateStopped || requested[inst.ID] {
				return false, nil
			}
			e.logf("starting %s of machine %s", inst.ID, e.MachineID)
			err = e.retry(
				ctx,
				func(ctx context.Context) error { return e.Driver.Start(ctx, inst) },
			)
			if err != nil {
				return false, fmt.Errorf("start %s: %w", inst.ID, err)
			}
			requested[inst.ID] = true
			return e.NoWait, nil
		})
}

func (e *Engine) stopAll(ctx context.Context, instances []Instance) error {
	var errs []error
	for _, inst := range instances {
		if inst.State != StateRunning && inst.State != StateStarting {
			continue
		}
		e.logf("stopping %s of machine %s", inst.ID, e.MachineID)
		err := e.retry(ctx, func(ctx context.Context) error { return e.Driver.Stop(ctx, inst) })
		if err != nil {
			errs = append(errs, fmt.Errorf("stop %s: %w", inst.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (e *Engine) allStopped(instances []Instance) (bool, error) {
	if len(instances) == 0 {
		return false, fmt.Errorf(
			"machine %s disappeared while stopping: %w",
			e.MachineID,
			ErrNotFound,
		)
	}
	for _, inst := range instances {
		if inst.State != StateStopped {
			return false, nil
		}
	}
	return true, nil
}

func (e *Engine) waitFor(
	ctx context.Context,
	what string,
	timeout time.Duration,
	done func(instances []Instance) (bool, error),
) error {
	spec := WaitSpec{What: what, Timeout: timeout, Backoff: e.Backoff}
	return Wait(ctx, spec, func(ctx context.Context) (bool, error) {
		instances, err := e.live(ctx)
		if err != nil {
			return false, err
		}
		return done(instances)
	})
}

func live(found []Instance) []Instance {
	var out []Instance
	for _, inst := range found {
		if inst.State != StateDeleting {
			out = append(out, inst)
		}
	}
	return out
}

func removalTargets(found []Instance, journal Journal) []Instance {
	targets := slices.Clone(found)
	for _, id := range journal.instanceIDs() {
		known := slices.ContainsFunc(targets, func(inst Instance) bool { return inst.ID == id })
		if !known {
			targets = append(targets, Instance{ID: id})
		}
	}
	return targets
}

func firstRunning(instances []Instance) (bool, error) {
	return len(instances) > 0 && instances[0].State == StateRunning, nil
}

func noneLeft(attempt string) func([]Instance) (bool, error) {
	return func(instances []Instance) (bool, error) {
		return len(ownedBy(instances, attempt)) == 0, nil
	}
}
