package main

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const sshProvider = "ssh"

func copyOfRepository(t *testing.T) repository {
	t.Helper()
	source, err := openRepo(".")
	if err != nil {
		t.Fatal(err)
	}
	copied := repository{root: t.TempDir()}
	for _, dir := range []string{".git", "lib"} {
		if err := os.Mkdir(filepath.Join(copied.root, dir), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	copyLibraries(t, source, copied)
	copyLists(t, source, copied)
	stubProviders(t, source, copied)
	return copied
}

func copyLibraries(t *testing.T, source, copied repository) {
	t.Helper()
	for _, dir := range []string{"cli", "machine", "spec"} {
		target := filepath.Join(copied.root, "lib", dir)
		if err := os.CopyFS(target, os.DirFS(filepath.Join(source.root, "lib", dir))); err != nil {
			t.Fatal(err)
		}
	}
}

func copyLists(t *testing.T, source, copied repository) {
	t.Helper()
	for _, file := range []string{
		"LICENSE", "README.md", "providers.json", "release-please-config.json",
	} {
		content, err := fs.ReadFile(os.DirFS(source.root), file)
		if err != nil {
			t.Fatal(err)
		}
		if err := copied.write(file, content); err != nil {
			t.Fatal(err)
		}
	}
}

func stubProviders(t *testing.T, source, copied repository) {
	t.Helper()
	providers, err := source.providers()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range providers {
		for _, file := range []string{"go.mod", "hack/provider/testdata/provider.yaml"} {
			if err := copied.write(name+"/"+file, nil); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestNewProviderBuildsAndIsListed(t *testing.T) {
	if testing.Short() {
		t.Skip("downloads modules")
	}
	for name, args := range map[string][]string{
		"first and plain":  {"aaa-demo"},
		"last and machine": {"zzz-demo", "--machine"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := copyOfRepository(t)
			var out bytes.Buffer
			if err := repo.create(t.Context(), args, &out); err != nil {
				t.Fatalf("new: %v\n%s", err, out.String())
			}
			if err := repo.checkIndex(); err != nil {
				t.Fatal(err)
			}
			vet := exec.CommandContext(t.Context(), "go", "vet", "./...")
			vet.Dir = filepath.Join(repo.root, args[0])
			if output, err := vet.CombinedOutput(); err != nil {
				t.Fatalf("go vet: %v\n%s", err, output)
			}
		})
	}
}

func TestNewRejectsBadNames(t *testing.T) {
	repo, err := openRepo(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Demo", "-demo", "demo_one", "lib", sshProvider} {
		if _, err := repo.newScaffold(name, false); err == nil {
			t.Errorf("%q was accepted", name)
		}
	}
}
