package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var unlikeTheRest = []string{"docker-sandbox", "harvester", "microsandbox"}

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
		if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
			return repository{root: root}, nil
		}
		parent := filepath.Dir(root)
		if parent == root {
			return repository{}, errors.New("not inside a checkout of the repository")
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
	return errors.Join(r.checkReleased(names), r.checkTested(names))
}

func (r repository) checkReleased(names []string) error {
	raw, err := os.ReadFile(filepath.Join(r.root, "release-please-config.json"))
	if err != nil {
		return err
	}
	var config struct {
		Packages map[string]struct {
			Component string `json:"component"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		return fmt.Errorf("parse release-please-config.json: %w", err)
	}
	released := slices.Sorted(maps.Keys(config.Packages))
	if !slices.Equal(names, released) {
		return fmt.Errorf(
			"release-please-config.json releases %v, the repository holds %v", released, names,
		)
	}
	for name, p := range config.Packages {
		if p.Component != name {
			return fmt.Errorf("release-please-config.json: %s has component %q", name, p.Component)
		}
	}
	return nil
}

func (r repository) checkTested(names []string) error {
	var missing []string
	for _, name := range names {
		golden := filepath.Join(r.root, name, "hack", "provider", "testdata", "provider.yaml")
		if _, err := os.Stat(golden); err != nil && !slices.Contains(unlikeTheRest, name) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("no hack/provider/testdata/provider.yaml golden file in %v", missing)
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
