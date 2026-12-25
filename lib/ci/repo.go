package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var shared = regexp.MustCompile(`^(\.github/(workflows|actions)/|lib/|\.golangci\.yaml)`)

type repository struct{ root string }

type providerIndex struct {
	SchemaVersion int             `json:"schemaVersion"`
	Providers     []providerEntry `json:"providers"`
}

type providerEntry struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

func openRepo(dir string) (repository, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return repository{}, err
	}
	for {
		if _, err := os.Stat(filepath.Join(root, "providers.json")); err == nil {
			return repository{root: root}, nil
		}
		parent := filepath.Dir(root)
		if parent == root {
			return repository{}, errors.New("providers.json not found above the working directory")
		}
		root = parent
	}
}

func (r repository) providers() ([]string, error) {
	modules, err := fs.Glob(os.DirFS(r.root), "*/go.mod")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(modules))
	for _, module := range modules {
		names = append(names, strings.TrimSuffix(module, "/go.mod"))
	}
	slices.Sort(names)
	return names, nil
}

func (r repository) checkIndex() error {
	raw, err := os.ReadFile(filepath.Join(r.root, "providers.json"))
	if err != nil {
		return err
	}
	var index providerIndex
	if err := json.Unmarshal(raw, &index); err != nil {
		return fmt.Errorf("parse providers.json: %w", err)
	}
	if index.SchemaVersion != 1 {
		return fmt.Errorf("providers.json has schemaVersion %d, want 1", index.SchemaVersion)
	}
	listed := make([]string, 0, len(index.Providers))
	for _, p := range index.Providers {
		if want := "devsy-org/devsy-provider-" + p.Name; p.Source != want {
			return fmt.Errorf("providers.json: %s has source %q, want %q", p.Name, p.Source, want)
		}
		listed = append(listed, p.Name)
	}
	names, err := r.providers()
	if err != nil {
		return err
	}
	if !slices.Equal(names, listed) {
		return fmt.Errorf("providers.json lists %v, the repository holds %v", listed, names)
	}
	return nil
}

func affected(providers, files []string) []string {
	if slices.ContainsFunc(files, shared.MatchString) {
		return providers
	}
	selected := []string{}
	for _, provider := range providers {
		if slices.ContainsFunc(files, func(file string) bool {
			return strings.HasPrefix(file, provider+"/")
		}) {
			selected = append(selected, provider)
		}
	}
	return selected
}

func (r repository) printChanged(ctx context.Context, base string, out io.Writer) error {
	providers, err := r.providers()
	if err != nil {
		return err
	}
	if base != "" && r.git(ctx, "cat-file", "-e", base+"^{commit}").Run() == nil {
		diff, err := r.git(ctx, "diff", "--name-only", base+"...HEAD").Output()
		if err != nil {
			return fmt.Errorf("diff against %s: %w", base, err)
		}
		providers = affected(providers, strings.Fields(string(diff)))
	}
	return json.NewEncoder(out).Encode(providers)
}

func (r repository) git(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // arguments come from CI
	cmd.Dir = r.root
	return cmd
}
