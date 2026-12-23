package main

import (
	"os"
	"strings"
	"testing"
)

var helpers = []string{
	"harvester-provider-darwin-amd64",
	"harvester-provider-darwin-arm64",
	"harvester-provider-linux-amd64",
	"harvester-provider-linux-arm64",
	"harvester-provider-windows-amd64.exe",
}

func checksumsFor(names []string) string {
	var out strings.Builder
	for _, name := range names {
		out.WriteString("sum-" + name + "  " + name + "\n")
	}
	return out.String()
}

func TestRender(t *testing.T) {
	manifest, err := os.ReadFile("../../provider.yaml")
	if err != nil {
		t.Fatal(err)
	}
	got, err := render(string(manifest), checksumsFor(helpers), "v1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "\nversion: v1.2.3\n") || strings.Contains(got, templateVersion+"/") {
		t.Fatal("version was not applied")
	}
	for _, name := range helpers {
		want := "/download/v1.2.3/" + name + "\n      checksum: sum-" + name + "\n"
		if !strings.Contains(got, want) {
			t.Errorf("missing checksum for %s", name)
		}
	}
}

func TestRenderRejectsIncompleteInput(t *testing.T) {
	manifest, err := os.ReadFile("../../provider.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct{ checksums, tag string }{
		"bad tag":        {checksumsFor(helpers), "1.2.3"},
		"missing helper": {checksumsFor(helpers[1:]), "v1.2.3"},
		"extra helper":   {checksumsFor(append(helpers[:5:5], "other")), "v1.2.3"},
	}
	for name, c := range cases {
		if _, err := render(string(manifest), c.checksums, c.tag); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
