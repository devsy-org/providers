package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

type release struct {
	Provider string `json:"provider"`
	Version  string `json:"version"`
}

var ownWorkflow = []string{"docker-sandbox", "microsandbox"}

func releasedPaths(released string) ([]string, error) {
	var paths []string
	if released == "" {
		return paths, nil
	}
	if err := json.Unmarshal([]byte(released), &paths); err != nil {
		return nil, fmt.Errorf("parse paths_released: %w", err)
	}
	return paths, nil
}

func splitReleases(outputs string, out io.Writer) error {
	var values map[string]string
	if err := json.Unmarshal([]byte(outputs), &values); err != nil {
		return fmt.Errorf("parse release-please outputs: %w", err)
	}
	paths, err := releasedPaths(values["paths_released"])
	if err != nil {
		return err
	}
	generic := []release{}
	versions := map[string]string{}
	for _, path := range paths {
		version := values[path+"--version"]
		if slices.Contains(ownWorkflow, path) {
			versions[path] = version
		} else {
			generic = append(generic, release{Provider: path, Version: version})
		}
	}
	return writeReleases(out, generic, versions)
}

func writeReleases(out io.Writer, generic []release, versions map[string]string) error {
	encoded, err := json.Marshal(generic)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "releases=%s\n", encoded); err != nil {
		return err
	}
	for _, name := range ownWorkflow {
		if _, err := fmt.Fprintf(out, "%s=%s\n", name, versions[name]); err != nil {
			return err
		}
	}
	return nil
}
