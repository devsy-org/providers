package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
)

func ghJSON(ctx context.Context, path string, into any) error {
	cmd := exec.CommandContext(ctx, "gh", "api", path) //nolint:gosec // paths built from CI values
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("gh api %s: %w", path, err)
	}
	return json.Unmarshal(raw, into)
}
