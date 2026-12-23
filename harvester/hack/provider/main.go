package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

const (
	templateVersion = "v0.0.0"
	helperPrefix    = "harvester-provider-"
)

var (
	versionPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
	helperPattern  = regexp.MustCompile(
		`(?m)^      path: https://\S+/(` + helperPrefix + `\S+)$`,
	)
)

func render(manifest, checksums, tag string) (string, error) {
	if !versionPattern.MatchString(tag) {
		return "", fmt.Errorf("invalid release tag %q", tag)
	}
	manifest = strings.ReplaceAll(manifest, "\r\n", "\n")
	if !strings.Contains(manifest, "\nversion: "+templateVersion+"\n") {
		return "", errors.New("provider.yaml must keep the template version")
	}
	manifest = strings.Replace(manifest, "\nversion: "+templateVersion+"\n", "\nversion: "+tag+"\n", 1)
	manifest = strings.ReplaceAll(manifest, "/download/"+templateVersion+"/", "/download/"+tag+"/")

	sums := map[string]string{}
	for line := range strings.Lines(checksums) {
		if fields := strings.Fields(line); len(fields) == 2 {
			sums[fields[1]] = fields[0]
		}
	}

	var missing []string
	helpers := 0
	rendered := helperPattern.ReplaceAllStringFunc(manifest, func(line string) string {
		name := helperPattern.FindStringSubmatch(line)[1]
		helpers++
		if sums[name] == "" {
			missing = append(missing, name)
		}
		return line + "\n      checksum: " + sums[name]
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("missing checksums for %s", strings.Join(missing, ", "))
	}
	if helpers == 0 || helpers != len(sums) {
		return "", fmt.Errorf("manifest lists %d helpers, checksums list %d", helpers, len(sums))
	}
	return rendered, nil
}

func run(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: provider <tag>")
	}
	manifest, err := os.ReadFile("provider.yaml")
	if err != nil {
		return err
	}
	checksums, err := os.ReadFile("dist/checksums.txt")
	if err != nil {
		return err
	}
	rendered, err := render(string(manifest), string(checksums), args[0])
	if err != nil {
		return err
	}
	_, err = os.Stdout.WriteString(rendered)
	return err
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
