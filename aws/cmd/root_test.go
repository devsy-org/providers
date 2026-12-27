package cmd

import (
	"strings"
	"testing"
)

func TestInvalidLoggingConfigStopsStatusCommand(t *testing.T) {
	const secret = "secret-value-canary"
	t.Setenv("DEVSY_LOG_LEVEL", secret)
	cmd := BuildRoot()
	cmd.SetArgs([]string{"status"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "DEVSY_LOG_LEVEL") ||
		strings.Contains(err.Error(), secret) {
		t.Fatalf("unexpected command error: %v", err)
	}
}
