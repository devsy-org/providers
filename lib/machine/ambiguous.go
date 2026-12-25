package machine

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

func (e *Engine) deleteUnambiguous(
	ctx context.Context,
	resources []Resource,
	journal Journal,
) ([]Resource, []string, []error) {
	if journal.Attempt == "" {
		if err := ambiguousResources(resources, journal); err != nil {
			return resources, nil, []error{err}
		}
	}
	return e.deleteResources(ctx, resources, journal.Attempt)
}

func (e *Engine) refuseAmbiguous(ctx context.Context, found []Instance, journal Journal) error {
	if journal.Attempt != "" {
		return nil
	}
	if err := ambiguousInstances(found, journal); err != nil {
		return err
	}
	strays, err := e.withStrays(ctx, nil)
	if err != nil {
		return err
	}
	return ambiguousResources(strays, journal)
}

func ambiguousInstances(found []Instance, journal Journal) error {
	recorded := journal.instanceIDs()
	var ids []string
	unknown := false
	for _, inst := range live(found) {
		ids = append(ids, inst.ID)
		unknown = unknown || !slices.Contains(recorded, inst.ID)
	}
	if unknown && len(ids) > 1 {
		return ambiguous("instances", ids)
	}
	return nil
}

func ambiguousResources(strays []Resource, journal Journal) error {
	loose := map[string][]string{}
	unrecorded := map[string]bool{}
	for _, stray := range strays {
		if slices.Contains(journal.Keep, stray) {
			continue
		}
		loose[stray.Kind] = append(loose[stray.Kind], stray.ID)
		unrecorded[stray.Kind] = unrecorded[stray.Kind] ||
			!slices.Contains(journal.Resources, stray)
	}
	for kind, ids := range loose {
		if unrecorded[kind] && len(ids) > 1 {
			return ambiguous(kind+"s", ids)
		}
	}
	return nil
}

func ambiguous(what string, ids []string) error {
	return fmt.Errorf(
		"found %d %s with this machine's name (%s): %w; they were left alone, "+
			"remove the extra ones in the cloud console and run delete again",
		len(ids), what, strings.Join(ids, ", "), ErrAmbiguous,
	)
}
