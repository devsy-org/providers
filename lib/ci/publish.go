package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type artifact struct {
	Path  string `json:"path"`
	Type  string `json:"type"`
	Extra extra  `json:"extra"`
}

type extra struct {
	ID string `json:"ID"`
}

type publisher struct {
	dir   string
	files *os.Root
	env   []string
}

func (p publisher) command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // arguments come from CI
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), p.env...)
	cmd.Stderr = os.Stderr
	return cmd
}

func (p publisher) run(ctx context.Context, name string, args ...string) error {
	cmd := p.command(ctx, name, args...)
	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

func (p publisher) build(ctx context.Context, tag string) error {
	err := p.run(ctx, "goreleaser", "release", "--clean", "--skip=publish,announce,validate")
	if err != nil {
		return err
	}
	manifest, err := p.command(ctx, "go", "run", "./hack/provider/main.go", tag).Output()
	if err != nil {
		return fmt.Errorf("generate provider.yaml: %w", err)
	}
	return p.files.WriteFile("dist/provider.yaml", manifest, 0o600)
}

func binaries(raw []byte) ([]string, error) {
	var artifacts []artifact
	if err := json.Unmarshal(raw, &artifacts); err != nil {
		return nil, fmt.Errorf("parse artifacts.json: %w", err)
	}
	var paths []string
	for _, a := range artifacts {
		if a.Type == "Uploadable Binary" || a.Type == "Binary" && a.Extra.ID == "default" {
			paths = append(paths, a.Path)
		}
	}
	if len(paths) == 0 {
		return nil, errors.New("the build produced no binaries")
	}
	slices.Sort(paths)
	return slices.Compact(paths), nil
}

func (p publisher) assets(provider string) ([]string, error) {
	raw, err := p.files.ReadFile("dist/artifacts.json")
	if err != nil {
		return nil, err
	}
	assets, err := binaries(raw)
	if err != nil {
		return nil, err
	}
	for _, required := range []string{"dist/checksums.txt", "dist/provider.yaml"} {
		info, err := p.files.Stat(required)
		if err != nil || info.Size() == 0 {
			return nil, fmt.Errorf("%s is missing or empty", required)
		}
		assets = append(assets, required)
	}
	if icon := provider + ".svg"; p.isFile(icon) {
		assets = append(assets, icon)
	}
	return assets, nil
}

func (p publisher) isFile(path string) bool {
	info, err := p.files.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func (p publisher) upload(ctx context.Context, provider, tag string, assets []string) error {
	repo := "devsy-org/devsy-provider-" + provider
	if p.command(ctx, "gh", "release", "view", tag, "--repo", repo).Run() != nil {
		err := p.run(
			ctx,
			"gh",
			"release",
			"create",
			tag,
			"--repo",
			repo,
			"--draft",
			"--title",
			tag,
			"--notes",
			fmt.Sprintf("Built from https://github.com/devsy-org/providers/releases/tag/%s-%s",
				provider, tag),
		)
		if err != nil {
			return err
		}
	}
	args := append([]string{"release", "upload", tag}, assets...)
	if err := p.run(ctx, "gh", append(args, "--repo", repo, "--clobber")...); err != nil {
		return err
	}
	return p.run(ctx, "gh", "release", "edit", tag, "--repo", repo, "--draft=false", "--latest")
}

func (r repository) publish(ctx context.Context, provider, version string, out io.Writer) error {
	providers, err := r.providers()
	if err != nil {
		return err
	}
	if !slices.Contains(providers, provider) {
		return fmt.Errorf("unknown provider %q", provider)
	}
	tag := "v" + strings.TrimPrefix(version, "v")
	dir := filepath.Join(r.root, provider)
	files, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = files.Close() }()
	p := publisher{dir: dir, files: files, env: []string{"GORELEASER_CURRENT_TAG=" + tag}}
	if err := p.build(ctx, tag); err != nil {
		return err
	}
	assets, err := p.assets(provider)
	if err != nil {
		return err
	}
	if os.Getenv("DRY_RUN") == "true" {
		_, err := fmt.Fprintln(out, strings.Join(assets, "\n"))
		return err
	}
	return p.upload(ctx, provider, tag, assets)
}
