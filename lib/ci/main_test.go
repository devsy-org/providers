package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestAffected(t *testing.T) {
	providers := []string{"aws", sshProvider}
	for name, test := range map[string]struct{ files, want []string }{
		"one provider": {[]string{"ssh/main.go"}, []string{"ssh"}},
		"shared code":  {[]string{"lib/spec/spec.go"}, providers},
		"workflows":    {[]string{".github/workflows/ci.yml"}, providers},
		"docs only":    {[]string{"README.md", "sshx/a"}, []string{}},
	} {
		if got := affected(providers, test.files); !slices.Equal(got, test.want) {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}

func TestIndexMatchesRepository(t *testing.T) {
	repo, err := openRepo(".")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.checkIndex(); err != nil {
		t.Fatal(err)
	}
}

func TestPublishDoesNotNeedTheProviderIndex(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o750); err != nil {
		t.Fatal(err)
	}
	repo, err := openRepo(root)
	if err != nil || repo.root != root {
		t.Fatalf("got %q, %v", repo.root, err)
	}
}

func TestSplitReleases(t *testing.T) {
	var out bytes.Buffer
	outputs := `{"paths_released":"[\"aws\",\"microsandbox\"]",` +
		`"aws--version":"1.2.3","microsandbox--version":"2.0.0"}`
	if err := splitReleases(outputs, &out); err != nil {
		t.Fatal(err)
	}
	want := "releases=[{\"provider\":\"aws\",\"version\":\"1.2.3\"}]\n" +
		"docker-sandbox=\nmicrosandbox=2.0.0\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
	out.Reset()
	if err := splitReleases(
		`{}`,
		&out,
	); err != nil ||
		!strings.HasPrefix(out.String(), "releases=[]\n") {
		t.Errorf("no releases: %q, %v", out.String(), err)
	}
}

func fakeAPI(pulls, checks string) api {
	return func(_ context.Context, path string, into any) error {
		if strings.Contains(path, "/check-runs") {
			return json.Unmarshal([]byte(checks), into)
		}
		return json.Unmarshal([]byte(pulls), into)
	}
}

func TestWaitForReleasePR(t *testing.T) {
	pr := `[{"number":7,"user":{"type":"Bot"},"head":{"sha":"abc","repo":{"full_name":"o/r"},` +
		`"ref":"release-please--branches--main--components--aws"}}]`
	run := func(pulls, checks string) (string, error) {
		var out bytes.Buffer
		w := waiter{repo: "o/r", get: fakeAPI(pulls, checks), every: time.Millisecond}
		err := w.run(context.Background(), &out)
		return out.String(), err
	}

	green := `{"check_runs":[{"status":"completed","conclusion":"success"}]}`
	if out, err := run(pr, green); err != nil || out != "number=7\nsha=abc\n" {
		t.Errorf("passed: %q, %v", out, err)
	}
	if out, err := run(`[]`, green); err != nil || out != "" {
		t.Errorf("none open: %q, %v", out, err)
	}
	failed := `{"check_runs":[{"status":"completed","conclusion":"failure"}]}`
	if _, err := run(pr, failed); err == nil || !strings.Contains(err.Error(), "#7(failure)") {
		t.Errorf("failed: %v", err)
	}
	if _, err := run(pr, `{"check_runs":[]}`); err == nil {
		t.Error("a pull request still pending at the deadline must fail")
	}
}

func TestBinaries(t *testing.T) {
	got, err := binaries([]byte(`[{"path":"dist/b","type":"Binary","extra":{"ID":"default"}},` +
		`{"path":"dist/a","type":"Uploadable Binary"},{"path":"dist/x","type":"Binary"},` +
		`{"path":"dist/a","type":"Uploadable Binary"}]`))
	if err != nil || !slices.Equal(got, []string{"dist/a", "dist/b"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := binaries([]byte(`[]`)); err == nil {
		t.Error("an empty build must fail")
	}
}
