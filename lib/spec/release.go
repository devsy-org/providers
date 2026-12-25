package spec

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"
)

const (
	checksumsPath = "dist/checksums.txt"
	iconBase      = "https://raw.githubusercontent.com/devsy-org/devsy/main/" +
		"desktop/src/renderer/public/icons/providers/"
)

const (
	linuxAMD64  = "linux/amd64"
	linuxARM64  = "linux/arm64"
	darwinAMD64 = "darwin/amd64"
	darwinARM64 = "darwin/arm64"
)

func Desktop() []string {
	return []string{linuxAMD64, linuxARM64, darwinAMD64, darwinARM64, "windows/amd64"}
}

func Unix() []string {
	return []string{linuxAMD64, linuxARM64, darwinAMD64, darwinARM64}
}

func Darwin() []string {
	return []string{darwinAMD64, darwinARM64}
}

func Linux() []string {
	return []string{linuxAMD64, linuxARM64}
}

func Icon(file string) string {
	return iconBase + file
}

type Definition func(*Release) Provider

type Release struct {
	Name      string
	Version   string
	Root      string
	Checksums map[string]string

	errs []error
}

func (r *Release) Binaries(platforms []string) []Binary {
	binaries := make([]Binary, 0, len(platforms))
	for _, platform := range platforms {
		binary, err := r.binary(platform)
		if err != nil {
			r.errs = append(r.errs, err)
			continue
		}
		binaries = append(binaries, binary)
	}
	return binaries
}

func (r *Release) Render(define Definition) ([]byte, error) {
	provider := define(r)
	if err := errors.Join(r.errs...); err != nil {
		return nil, err
	}
	provider.Name = r.Name
	provider.Version = r.Version
	output, err := yaml.Marshal(provider)
	if err != nil {
		return nil, fmt.Errorf("marshal yaml: %w", err)
	}
	return output, nil
}

func (r *Release) published() bool {
	return strings.Contains(r.Root, "github.com") && strings.Contains(r.Root, "/releases/")
}

func (r *Release) binary(platform string) (Binary, error) {
	goos, arch, ok := strings.Cut(platform, "/")
	if !ok {
		return Binary{}, fmt.Errorf("invalid platform %q", platform)
	}

	file := fmt.Sprintf("devsy-provider-%s-%s-%s", r.Name, goos, arch)
	if goos == "windows" {
		file += ".exe"
	}

	checksum := r.Checksums[file]
	if checksum == "" && r.published() {
		return Binary{}, fmt.Errorf("missing checksum for %s", file)
	}

	location, err := r.location(goos, arch, file)
	if err != nil {
		return Binary{}, err
	}
	return Binary{OS: goos, Arch: arch, Path: location, Checksum: checksum}, nil
}

func (r *Release) location(goos, arch, file string) (string, error) {
	remote := strings.HasPrefix(r.Root, "http://") || strings.HasPrefix(r.Root, "https://")
	elements := []string{file}
	if !r.published() {
		variant := "v1"
		if arch == "arm64" {
			variant = "v8.0"
		}
		elements = []string{fmt.Sprintf("build_%s_%s_%s", goos, arch, variant), file}
	}

	if remote {
		base, err := url.Parse(r.Root)
		if err != nil {
			return "", fmt.Errorf("parse PROJECT_ROOT: %w", err)
		}
		base.RawPath = path.Join(append([]string{"/", base.EscapedPath()}, elements...)...)
		if base.Path, err = url.PathUnescape(base.RawPath); err != nil {
			return "", fmt.Errorf("parse PROJECT_ROOT path: %w", err)
		}
		return base.String(), nil
	}
	root, err := filepath.Abs(r.Root)
	if err != nil {
		return "", fmt.Errorf("resolve PROJECT_ROOT: %w", err)
	}
	return filepath.Join(append([]string{root}, elements...)...), nil
}

func ParseChecksums(reader io.Reader) (map[string]string, error) {
	checksums := map[string]string{}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		if fields := strings.Fields(scanner.Text()); len(fields) == 2 {
			checksums[fields[1]] = fields[0]
		}
	}
	return checksums, scanner.Err()
}

func newRelease(name, version string) (*Release, error) {
	file, err := os.Open(checksumsPath)
	if err != nil {
		return nil, fmt.Errorf("open checksums: %w", err)
	}
	defer func() { _ = file.Close() }()

	checksums, err := ParseChecksums(file)
	if err != nil {
		return nil, fmt.Errorf("parse checksums: %w", err)
	}

	root := os.Getenv("PROJECT_ROOT")
	if root == "" {
		owner := os.Getenv("GITHUB_OWNER")
		if owner == "" {
			owner = "devsy-org"
		}
		root = fmt.Sprintf(
			"https://github.com/%s/devsy-provider-%s/releases/download/%s",
			owner, name, version,
		)
	}
	return &Release{Name: name, Version: version, Root: root, Checksums: checksums}, nil
}

func run(name string, args []string, out io.Writer, define Definition) error {
	if len(args) != 1 {
		return errors.New("expected the version as the only argument")
	}
	release, err := newRelease(name, args[0])
	if err != nil {
		return err
	}
	output, err := release.Render(define)
	if err != nil {
		return err
	}
	_, err = out.Write(output)
	return err
}

func Main(name string, define Definition) {
	if err := run(name, os.Args[1:], os.Stdout, define); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
