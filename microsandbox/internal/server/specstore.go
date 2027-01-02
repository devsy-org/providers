package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/devsy-org/providers/microsandbox/internal/msb"
)

type specStore struct{ dir string }

func defaultSpecStore() specStore {
	home := os.Getenv("MSB_HOME")
	if home == "" {
		user, err := os.UserHomeDir()
		if err != nil {
			return specStore{}
		}
		home = filepath.Join(user, ".microsandbox")
	}
	return specStore{dir: filepath.Join(home, "devsy-sandboxes")}
}

func (s specStore) path(sandbox string) string {
	return filepath.Join(s.dir, sandbox+".json")
}

func (s specStore) save(sandbox string, spec msb.Spec) error {
	if s.dir == "" {
		return errors.New("no directory to record the sandbox settings in")
	}
	data, err := json.Marshal(spec)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(s.dir, "spec-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, err = file.Write(data)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), s.path(sandbox))
}

func (s specStore) load(sandbox string) (msb.Spec, bool, error) {
	var spec msb.Spec
	data, err := os.ReadFile(s.path(sandbox))
	if errors.Is(err, fs.ErrNotExist) {
		return spec, false, nil
	}
	if err != nil {
		return spec, false, err
	}
	err = json.Unmarshal(data, &spec)
	return spec, err == nil, err
}

func (s specStore) remove(sandbox string) error {
	err := os.Remove(s.path(sandbox))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
