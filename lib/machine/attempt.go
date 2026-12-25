package machine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Marker interface {
	MarksAttempts()
}

var ErrNotMine = errors.New("not made by this machine's create")

func newAttempt() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func ownedBy(found []Instance, attempt string) []Instance {
	if attempt == "" {
		return found
	}
	var out []Instance
	for _, inst := range found {
		if inst.Attempt == attempt {
			out = append(out, inst)
		}
	}
	return out
}

func targetsFor(found []Instance, journal Journal) (targets []Instance, others []string) {
	for _, inst := range removalTargets(found, journal) {
		listed := slices.ContainsFunc(found, func(f Instance) bool { return f.ID == inst.ID })
		if journal.Attempt != "" && listed && inst.Attempt != journal.Attempt {
			if inst.State != StateDeleting {
				others = append(others, KindInstance+" "+inst.ID)
			}
			continue
		}
		inst.Attempt = journal.Attempt
		targets = append(targets, inst)
	}
	return targets, others
}

func leftAlone(others []string) string {
	return "left alone because this machine's create did not mark them: " +
		strings.Join(others, ", ") + "; check them in the cloud console"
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
