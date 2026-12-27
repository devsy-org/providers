package spec

import (
	"path/filepath"
	"strings"
	"testing"
)

func release(root string) *Release {
	return &Release{
		Name:      "demo",
		Version:   "v1.0.0",
		Root:      root,
		Checksums: map[string]string{"devsy-provider-demo-windows-amd64.exe": "abc"},
	}
}

func TestBinaryPaths(t *testing.T) {
	local, err := filepath.Abs("dist")
	if err != nil {
		t.Fatal(err)
	}
	file := "devsy-provider-demo-windows-amd64.exe"
	for root, want := range map[string]string{
		"https://github.com/o/r/releases/download/v1": "https://github.com/o/r/releases/download/v1/" + file,
		"http://localhost:1/x":                        "http://localhost:1/x/build_windows_amd64_v1/" + file,
		"dist":                                        filepath.Join(local, "build_windows_amd64_v1", file),
		"http://localhost:1/a%2Fb":                    "http://localhost:1/a%2Fb/build_windows_amd64_v1/" + file,
	} {
		got := release(root).Binaries([]string{"windows/amd64"})
		if len(got) != 1 || got[0].Path != want || got[0].Checksum != "abc" {
			t.Errorf("root %q: got %+v, want path %q", root, got, want)
		}
	}
}

func TestPublishedReleaseNeedsEveryChecksum(t *testing.T) {
	r := release("https://github.com/o/r/releases/download/v1")
	_, err := r.Render(func(r *Release) Provider {
		return Provider{Binaries: Binaries{"DEMO": r.Binaries(Linux())}}
	})
	if err == nil || !strings.Contains(err.Error(), "devsy-provider-demo-linux-amd64") {
		t.Fatalf("expected a missing checksum error, got %v", err)
	}
}

func TestParseChecksums(t *testing.T) {
	got, err := ParseChecksums(strings.NewReader("aa  one\nbb two\n\n"))
	if err != nil || got["one"] != "aa" || got["two"] != "bb" || len(got) != 2 {
		t.Fatalf("got %v, %v", got, err)
	}
}
