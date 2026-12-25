package machine

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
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
