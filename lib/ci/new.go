package main

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/template"
)

//go:embed all:templates
var templates embed.FS

var providerName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

const maxNameLength = 32

type scaffold struct {
	Name    string
	Env     string
	Go      string
	Machine bool
}

func (s scaffold) files() map[string]string {
	files := map[string]string{
		"go.mod":                       "common/go.mod",
		"main.go":                      "common/main.go",
		".gitignore":                   "common/.gitignore",
		".goreleaser.yml":              "common/.goreleaser.yml",
		"README.md":                    "common/README.md",
		"cmd/root.go":                  "common/root.go",
		"hack/provider/golden_test.go": "common/golden_test.go",
		"cmd/commands.go":              "plain/commands.go",
		"hack/provider/main.go":        "plain/spec.go",
	}
	if s.Machine {
		files["cmd/commands.go"] = "machine/commands.go"
		files["hack/provider/main.go"] = "machine/spec.go"
		files["pkg/provider/driver.go"] = "machine/driver.go"
	}
	return files
}

func (s scaffold) render(source string) ([]byte, error) {
	name := path.Join("templates", source+".tmpl")
	parsed, err := template.New(path.Base(name)).Delims("[[", "]]").ParseFS(templates, name)
	if err != nil {
		return nil, err
	}
	var out strings.Builder
	if err := parsed.Execute(&out, s); err != nil {
		return nil, err
	}
	return []byte(out.String()), nil
}

func (r repository) newScaffold(name string, machine bool) (scaffold, error) {
	if !providerName.MatchString(name) || len(name) > maxNameLength || name == "lib" {
		return scaffold{}, fmt.Errorf(
			"%q is not a provider name: use up to %d lowercase letters, numbers and dashes",
			name, maxNameLength,
		)
	}
	if _, err := fs.Stat(os.DirFS(r.root), name); err == nil {
		return scaffold{}, fmt.Errorf("%s already exists", name)
	}
	version, err := r.goVersion("lib/cli/go.mod")
	if err != nil {
		return scaffold{}, err
	}
	env := strings.ToUpper(strings.ReplaceAll(name, "-", "_")) + "_PROVIDER"
	return scaffold{Name: name, Env: env, Go: version, Machine: machine}, nil
}

func (r repository) goVersion(module string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(module)))
	if err != nil {
		return "", err
	}
	for line := range strings.Lines(string(raw)) {
		if version, ok := strings.CutPrefix(strings.TrimSpace(line), "go "); ok {
			return version, nil
		}
	}
	return "", errors.New(module + " has no go directive")
}

func (r repository) write(name string, content []byte) error {
	target := filepath.Join(r.root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return err
	}
	return os.WriteFile(target, content, 0o644) //nolint:gosec // repository source file
}

func (r repository) writeFiles(s scaffold) error {
	for file, source := range s.files() {
		content, err := s.render(source)
		if err != nil {
			return fmt.Errorf("render %s: %w", file, err)
		}
		if err := r.write(path.Join(s.Name, file), content); err != nil {
			return err
		}
	}
	license, err := os.ReadFile(filepath.Join(r.root, "LICENSE"))
	if err != nil {
		return err
	}
	return r.write(path.Join(s.Name, "LICENSE"), license)
}

type insertion struct {
	file      string
	entries   *regexp.Regexp
	block     string
	separator string
	closing   string
}

func (r repository) register(name string) error {
	insertions := []insertion{
		{
			file:    "providers.json",
			entries: regexp.MustCompile(`(?m)^ {4}\{\s*"name": "([a-z0-9-]+)"[^\n]*\n`),
			block: fmt.Sprintf(
				`    { "name": %q, "source": "devsy-org/devsy-provider-%s" }`, name, name,
			),
			separator: ",",
			closing:   "\n  ]",
		},
		{
			file:    "release-please-config.json",
			entries: regexp.MustCompile(`(?m)^ {4}"([a-z0-9-]+)": \{\n`),
			block: fmt.Sprintf(`    %q: {
      "component": %q,
      "initial-version": "0.1.0",
      "changelog-path": "CHANGELOG.md",
      "bump-minor-pre-major": true,
      "bump-patch-for-minor-pre-major": true
    }`, name, name),
			separator: ",",
			closing:   "\n  },",
		},
		{
			file:    "README.md",
			entries: regexp.MustCompile(`(?m)^\| \[([a-z0-9-]+)\][^\n]*\n`),
			block: fmt.Sprintf(
				"| [%[1]s](./%[1]s) | [devsy-provider-%[1]s]"+
					"(https://github.com/devsy-org/devsy-provider-%[1]s/releases) |",
				name,
			),
			closing: "\n\nInstall a provider",
		},
	}
	for _, i := range insertions {
		if err := r.insert(name, i); err != nil {
			return err
		}
	}
	return nil
}

func (r repository) insert(name string, i insertion) error {
	raw, err := os.ReadFile(filepath.Join(r.root, i.file))
	if err != nil {
		return err
	}
	matches := i.entries.FindAllSubmatchIndex(raw, -1)
	at := slices.IndexFunc(matches, func(m []int) bool {
		return string(raw[m[2]:m[3]]) > name
	})
	position, text := 0, i.block+i.separator+"\n"
	if at >= 0 {
		position = matches[at][0]
	} else {
		position, text = bytes.LastIndex(raw, []byte(i.closing)), i.separator+"\n"+i.block
	}
	if len(matches) == 0 || position < 0 {
		return fmt.Errorf("%s: no list to add %s to", i.file, name)
	}
	return r.write(i.file, slices.Concat(raw[:position], []byte(text), raw[position:]))
}

func (r repository) create(ctx context.Context, args []string, out io.Writer) error {
	machine := slices.Contains(args, "--machine")
	names := slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--machine" })
	if len(names) != 1 {
		return errors.New(usage)
	}
	s, err := r.newScaffold(names[0], machine)
	if err != nil {
		return err
	}
	if err := r.writeFiles(s); err != nil {
		return err
	}
	if err := r.register(s.Name); err != nil {
		return err
	}
	for _, command := range [][]string{
		{"go", "mod", "tidy"},
		{"go", "test", "./hack/provider", "-update"},
	} {
		cmd := exec.CommandContext(ctx, command[0], command[1:]...) //nolint:gosec // fixed commands
		cmd.Dir = filepath.Join(r.root, s.Name)
		cmd.Stdout, cmd.Stderr = out, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", strings.Join(command, " "), err)
		}
	}
	_, err = fmt.Fprintf(out, "created %s; next steps are in CONTRIBUTING.md\n", s.Name)
	return err
}
