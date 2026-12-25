// Package spectest keeps a reviewable copy of each generated provider.yaml.
package spectest

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/devsy-org/providers/lib/spec"
)

var update = flag.Bool("update", false, "rewrite testdata/provider.yaml")

func Golden(t *testing.T, name string, define spec.Definition) {
	t.Helper()

	got, err := release(name).Render(define)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	path := filepath.Join("testdata", "provider.yaml")
	if *update {
		write(t, path, got)
		return
	}
	compare(t, path, got)
}

func release(name string) *spec.Release {
	r := &spec.Release{
		Name:      name,
		Version:   "v0.0.0",
		Root:      "https://github.com/devsy-org/devsy-provider-" + name + "/releases/download/v0.0.0",
		Checksums: map[string]string{},
	}
	for _, platform := range spec.Desktop() {
		file := fmt.Sprintf("devsy-provider-%s-%s", name, strings.ReplaceAll(platform, "/", "-"))
		if strings.HasPrefix(platform, "windows/") {
			file += ".exe"
		}
		r.Checksums[file] = strings.Repeat("0", 64)
	}
	return r
}

func write(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
}

func compare(t *testing.T, path string, got []byte) {
	t.Helper()
	want, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatalf("read golden file: %v", err)
	}
	if !bytes.Equal(got, bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Error("provider.yaml changed; review it with: go test ./hack/provider -update")
	}
}
