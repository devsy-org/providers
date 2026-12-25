package machine

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

const (
	JournalFile   = "engine-state.json"
	PhaseCreating = "creating"
	PhaseReady    = "ready"

	journalVersion = 1
)

type Journal struct {
	Version   int        `json:"version"`
	Phase     string     `json:"phase,omitempty"`
	Attempt   string     `json:"attempt,omitempty"`
	Resources []Resource `json:"resources,omitempty"`
	Keep      []Resource `json:"keep,omitempty"`
}

func (j Journal) others() []Resource {
	var out []Resource
	for _, r := range j.Resources {
		if r.Kind != KindInstance {
			out = append(out, r)
		}
	}
	return out
}

func (j Journal) instanceIDs() []string {
	var out []string
	for _, r := range j.Resources {
		if r.Kind == KindInstance {
			out = append(out, r.ID)
		}
	}
	return out
}

func (j Journal) knows(instanceID string) bool {
	return j.Phase == PhaseReady && slices.Contains(j.instanceIDs(), instanceID)
}

func journalPath(folder string) string {
	return filepath.Join(folder, JournalFile)
}

func LoadJournal(folder string) (Journal, error) {
	if folder == "" {
		return Journal{}, nil
	}
	raw, err := os.ReadFile(journalPath(folder))
	if errors.Is(err, fs.ErrNotExist) {
		return Journal{}, nil
	}
	if err != nil {
		return Journal{}, fmt.Errorf("read machine state: %w", err)
	}
	var j Journal
	if err := json.Unmarshal(raw, &j); err != nil {
		return Journal{}, fmt.Errorf("read machine state %s: %w", journalPath(folder), err)
	}
	if j.Version > journalVersion {
		return Journal{}, fmt.Errorf(
			"machine state %s was written by a newer provider version; update the provider",
			journalPath(folder),
		)
	}
	return j, nil
}

func saveJournal(folder string, j Journal) error {
	if folder == "" {
		return nil
	}
	j.Version = journalVersion
	raw, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return fmt.Errorf("write machine state: %w", err)
	}
	tmp, err := os.CreateTemp(folder, JournalFile+".*")
	if err != nil {
		return fmt.Errorf("write machine state: %w", err)
	}
	_, writeErr := tmp.Write(raw)
	closeErr := tmp.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("write machine state: %w", err)
	}
	if err := os.Rename(tmp.Name(), journalPath(folder)); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("write machine state: %w", err)
	}
	return nil
}

func removeJournal(folder string) error {
	if folder == "" {
		return nil
	}
	err := os.Remove(journalPath(folder))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

type Tx struct {
	folder  string
	journal Journal
}

func (t *Tx) Record(resource Resource) error {
	if slices.Contains(t.journal.Resources, resource) || slices.Contains(t.journal.Keep, resource) {
		return nil
	}
	t.journal.Resources = append(t.journal.Resources, resource)
	return saveJournal(t.folder, t.journal)
}

func (t *Tx) Forget(resource Resource) error {
	t.journal.Resources = slices.DeleteFunc(t.journal.Resources, func(r Resource) bool {
		return r == resource
	})
	return saveJournal(t.folder, t.journal)
}

func (t *Tx) Attempt() string {
	return t.journal.Attempt
}

func (t *Tx) Resources() []Resource {
	return slices.Clone(t.journal.Resources)
}
