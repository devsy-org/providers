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
	return Retry(ctx, 4, e.Backoff, e.retryable, fn)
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

func live(found []Instance) []Instance {
	var out []Instance
	for _, inst := range found {
		if inst.State != StateDeleting {
			out = append(out, inst)
		}
	}
	return out
}

func (e *Engine) live(ctx context.Context) ([]Instance, error) {
	found, err := e.find(ctx)
	if err != nil {
		return nil, err
	}
	return live(found), nil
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
	journal, err := LoadJournal(e.Folder)
	if err != nil {
		return err
	}
	found, err := e.find(ctx)
	if err != nil {
		return err
	}
	if journal.Phase == PhaseCreating {
		e.logf("removing what an earlier failed create of %s left behind", e.MachineID)
		if err := e.remove(ctx, found, journal); err != nil {
			return fmt.Errorf("remove what an earlier failed create left behind: %w", err)
		}
		found = nil
	}
	if existing := live(found); len(existing) > 0 {
		e.logf("machine %s already exists as %s, using it", e.MachineID, existing[0].ID)
		if err := e.ensureRunning(ctx, timeouts.Create); err != nil {
			return err
		}
		return e.markReady(journal, existing)
	}

	tx := &Tx{folder: e.Folder, journal: Journal{Phase: PhaseCreating}}
	if err := saveJournal(e.Folder, tx.journal); err != nil {
		return err
	}
	createCtx, cancel := context.WithTimeout(ctx, timeouts.Create)
	defer cancel()
	err = e.Driver.Create(createCtx, tx)
	if err == nil && !e.NoWait {
		err = e.waitRunning(createCtx, timeouts.Create)
	}
	if err != nil {
		if ctx.Err() == nil && errors.Is(createCtx.Err(), context.DeadlineExceeded) {
			err = fmt.Errorf("timed out after %s: %w", timeouts.Create, err)
		}
		return e.rollback(ctx, tx, fmt.Errorf("create machine %s: %w", e.MachineID, err))
	}
	tx.journal.Phase = PhaseReady
	return saveJournal(e.Folder, tx.journal)
}

func (e *Engine) markReady(journal Journal, existing []Instance) error {
	if e.Folder == "" || journal.Phase == PhaseReady {
		return nil
	}
	journal.Phase = PhaseReady
	for _, inst := range existing {
		r := Resource{Kind: KindInstance, ID: inst.ID}
		if !slices.Contains(journal.Resources, r) {
			journal.Resources = append(journal.Resources, r)
		}
	}
	return saveJournal(e.Folder, journal)
}

func (e *Engine) rollback(ctx context.Context, tx *Tx, cause error) error {
	timeouts := e.Timeouts.withDefaults()
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeouts.Cleanup)
	defer cancel()
	e.logf("create failed, removing what was made for %s", e.MachineID)

	found, findErr := e.find(cleanupCtx)
	if findErr != nil {
		found = nil
	}
	removeErr := e.remove(cleanupCtx, found, tx.journal)
	if err := errors.Join(findErr, removeErr); err != nil {
		return fmt.Errorf("%w\n%w: %w", cause, ErrCleanupIncomplete, err)
	}
	return cause
}

func (e *Engine) remove(ctx context.Context, found []Instance, journal Journal) error {
	timeouts := e.Timeouts.withDefaults()
	ctx, cancel := context.WithTimeout(ctx, timeouts.Delete)
	defer cancel()

	targets := map[string]Instance{}
	var order []string
	for _, inst := range found {
		targets[inst.ID] = inst
		order = append(order, inst.ID)
	}
	for _, id := range journal.instanceIDs() {
		if _, ok := targets[id]; !ok {
			targets[id] = Instance{ID: id}
			order = append(order, id)
		}
	}

	var errs []error
	for _, id := range order {
		inst := targets[id]
		if inst.State == StateDeleting {
			continue
		}
		e.logf("deleting %s of machine %s", inst.ID, e.MachineID)
		err := e.retry(ctx, func(ctx context.Context) error { return e.Driver.Delete(ctx, inst) })
		if err != nil {
			errs = append(errs, fmt.Errorf("delete %s: %w", inst.ID, err))
		}
	}

	others := journal.others()
	slices.Reverse(others)
	var kept []Resource
	for _, res := range others {
		if len(errs) > 0 {
			kept = append(kept, res)
			continue
		}
		if err := e.deleteResource(ctx, res); err != nil {
			errs = append(errs, err)
			kept = append(kept, res)
		}
	}

	if len(errs) == 0 && !e.NoWait {
		if err := e.waitGone(ctx, timeouts.Delete); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		slices.Reverse(kept)
		left := Journal{Phase: journal.Phase, Resources: kept}
		for _, id := range journal.instanceIDs() {
			left.Resources = append(left.Resources, Resource{Kind: KindInstance, ID: id})
		}
		if journal.Phase != "" || len(left.Resources) > 0 {
			errs = append(errs, saveJournal(e.Folder, left))
		}
		return errors.Join(errs...)
	}
	return removeJournal(e.Folder)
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

func (e *Engine) Delete(ctx context.Context) error {
	journal, journalErr := LoadJournal(e.Folder)
	if journalErr != nil {
		e.logf("ignoring unreadable machine state: %v", journalErr)
		journal = Journal{}
	}
	found, err := e.find(ctx)
	if err != nil {
		return err
	}
	if len(found) == 0 && len(journal.Resources) == 0 {
		e.logf("machine %s does not exist, nothing to delete", e.MachineID)
		return removeJournal(e.Folder)
	}
	if err := e.remove(ctx, found, journal); err != nil {
		return fmt.Errorf("delete machine %s: %w", e.MachineID, err)
	}
	return nil
}

func (e *Engine) Stop(ctx context.Context) error {
	timeouts := e.Timeouts.withDefaults()
	instances, err := e.live(ctx)
	if err != nil {
		return err
	}
	if len(instances) == 0 {
		return fmt.Errorf("stop machine %s: %w", e.MachineID, ErrNotFound)
	}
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
	if err := errors.Join(errs...); err != nil {
		return err
	}
	if e.NoWait {
		return nil
	}
	return e.waitFor(ctx, "machine "+e.MachineID+" to stop", timeouts.Stop,
		func(instances []Instance) (bool, error) {
			if len(instances) == 0 {
				return false, fmt.Errorf("machine %s disappeared while stopping: %w", e.MachineID, ErrNotFound)
			}
			for _, inst := range instances {
				if inst.State != StateStopped {
					return false, nil
				}
			}
			return true, nil
		})
}

func (e *Engine) Start(ctx context.Context) error {
	timeouts := e.Timeouts.withDefaults()
	instances, err := e.live(ctx)
	if err != nil {
		return err
	}
	if len(instances) == 0 {
		return fmt.Errorf("start machine %s: %w", e.MachineID, ErrNotFound)
	}
	return e.ensureRunning(ctx, timeouts.Start)
}

func (e *Engine) ensureRunning(ctx context.Context, timeout time.Duration) error {
	requested := map[string]bool{}
	return e.waitFor(ctx, "machine "+e.MachineID+" to run", timeout,
		func(instances []Instance) (bool, error) {
			if len(instances) == 0 {
				return false, fmt.Errorf("machine %s disappeared while starting: %w", e.MachineID, ErrNotFound)
			}
			inst := instances[0]
			switch inst.State {
			case StateRunning:
				return true, nil
			case StateStopped:
				if requested[inst.ID] {
					return false, nil
				}
				e.logf("starting %s of machine %s", inst.ID, e.MachineID)
				err := e.retry(ctx, func(ctx context.Context) error { return e.Driver.Start(ctx, inst) })
				if err != nil {
					return false, fmt.Errorf("start %s: %w", inst.ID, err)
				}
				requested[inst.ID] = true
				return e.NoWait, nil
			case StateStarting, StateStopping, StateDeleting:
				return false, nil
			}
			return false, nil
		})
}

func (e *Engine) waitRunning(ctx context.Context, timeout time.Duration) error {
	return e.waitFor(ctx, "machine "+e.MachineID+" to run", timeout,
		func(instances []Instance) (bool, error) {
			return len(instances) > 0 && instances[0].State == StateRunning, nil
		})
}

func (e *Engine) waitGone(ctx context.Context, timeout time.Duration) error {
	return e.waitFor(ctx, "machine "+e.MachineID+" to be deleted", timeout,
		func(instances []Instance) (bool, error) {
			return len(instances) == 0, nil
		})
}

func (e *Engine) waitFor(
	ctx context.Context,
	what string,
	timeout time.Duration,
	done func(instances []Instance) (bool, error),
) error {
	return Wait(ctx, what, timeout, e.Backoff, func(ctx context.Context) (bool, error) {
		instances, err := e.live(ctx)
		if err != nil {
			return false, err
		}
		return done(instances)
	})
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
