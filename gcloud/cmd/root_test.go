package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/devsy-org/devsy/pkg/log"
	"github.com/spf13/cobra"
)

const (
	infoLevel        = "info"
	warnLevel        = "warn"
	errorLevel       = "error"
	testProbe        = "probe"
	debugOn          = "true"
	diagnosticCanary = "diagnostic-canary"
	tokenCanary      = "known-private-token-canary"
)

func TestRootLoggingConfiguration(t *testing.T) {
	for _, tc := range []struct {
		level string
		debug string
		want  string
	}{
		{"", "", infoLevel},
		{errorLevel, "", errorLevel},
		{warnLevel, "", warnLevel},
		{infoLevel, "", infoLevel},
		{"debug", "", "debug"},
		{"trace", "", "trace"},
		{"WaRn", "", warnLevel},
		{"", debugOn, log.LevelDebugName},
		{infoLevel, debugOn, infoLevel},
		{"", "1", infoLevel},
	} {
		t.Run("level_"+tc.level+"_debug_"+tc.debug, func(t *testing.T) {
			setOrUnsetEnv(t, "DEVSY_LOG_LEVEL", tc.level)
			setOrUnsetEnv(t, "DEVSY_DEBUG", tc.debug)
			t.Setenv("DEVSY_LOG_FORMAT", "")
			ran := false
			root := NewRootCmd()
			root.AddCommand(
				&cobra.Command{Use: testProbe, Run: func(*cobra.Command, []string) { ran = true }},
			)
			root.SetArgs([]string{testProbe})
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			if !ran || log.LevelString() != tc.want {
				t.Fatalf(
					"command ran = %v, effective level = %q, want %q",
					ran,
					log.LevelString(),
					tc.want,
				)
			}
		})
	}
}

func TestRootDiagnosticStream(t *testing.T) {
	if os.Getenv("GCLOUD_LOG_TEST_CHILD") == "1" {
		root := NewRootCmd()
		root.AddCommand(&cobra.Command{Use: testProbe, RunE: func(*cobra.Command, []string) error {
			log.Error(diagnosticCanary+" ", os.Getenv("GCLOUD_PROVIDER_TOKEN"))
			_, err := fmt.Fprint(os.Stdout, "protocol-canary")
			return err
		}})
		root.SetArgs([]string{testProbe})
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		return
	}

	for _, tc := range []struct {
		format string
		assert func(*testing.T, []byte)
	}{
		{"", assertRootJSONDiagnostic},
		{"auto", assertRootJSONDiagnostic},
		{"json", assertRootJSONDiagnostic},
		{"JsOn", assertRootJSONDiagnostic},
		{"text", assertRootTextDiagnostic},
		{"plain", assertRootTextDiagnostic},
		{"logfmt", assertRootLogfmtDiagnostic},
	} {
		t.Run("format_"+tc.format, func(t *testing.T) {
			child := rootDiagnosticChild(t)
			child.Env = append(
				os.Environ(),
				"GCLOUD_LOG_TEST_CHILD=1",
				"DEVSY_LOG_LEVEL=warn",
				"DEVSY_LOG_FORMAT="+tc.format,
				"GCLOUD_PROVIDER_TOKEN="+tokenCanary,
			)
			var stdout, stderr bytes.Buffer
			child.Stdout = &stdout
			child.Stderr = &stderr
			if err := child.Run(); err != nil {
				t.Fatalf("child failed: %v, stderr: %s", err, stderr.String())
			}
			tc.assert(t, stderr.Bytes())
			if !strings.Contains(stdout.String(), "protocol-canary") ||
				strings.Contains(stdout.String(), diagnosticCanary) {
				t.Fatalf("unexpected stdout: %q", stdout.String())
			}
		})
	}
}

func TestRootRejectsInvalidLoggingBeforeCommand(t *testing.T) {
	for _, name := range []string{"DEVSY_LOG_LEVEL", "DEVSY_LOG_FORMAT"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("DEVSY_LOG_LEVEL", infoLevel)
			t.Setenv("DEVSY_LOG_FORMAT", "json")
			const secret = "secret-canary-invalid-value"
			t.Setenv(name, secret)
			ran := false
			root := NewRootCmd()
			root.AddCommand(
				&cobra.Command{Use: testProbe, Run: func(*cobra.Command, []string) { ran = true }},
			)
			root.SetArgs([]string{testProbe})
			err := root.Execute()
			if err == nil || !strings.Contains(err.Error(), name) ||
				strings.Contains(err.Error(), secret) ||
				ran {
				t.Fatalf("command ran = %v, error = %v", ran, err)
			}
		})
	}
}

func assertRootJSONDiagnostic(t *testing.T, output []byte) {
	t.Helper()
	var record struct {
		Level string `json:"level"`
		Msg   string `json:"msg"`
		TS    string `json:"ts"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(output), &record); err != nil {
		t.Fatalf("invalid diagnostic JSON: %v, stderr: %s", err, output)
	}
	if record.Level != errorLevel || !isRedactedDiagnostic(record.Msg) || record.TS == "" {
		t.Fatalf("unexpected diagnostic: %+v", record)
	}
}

// assertRootTextDiagnostic expects the uncolored console layout: ts, LEVEL and msg split by tabs.
func assertRootTextDiagnostic(t *testing.T, output []byte) {
	t.Helper()
	fields := strings.Split(diagnosticLine(t, output), "\t")
	if len(fields) != 3 || fields[0] == "" || fields[1] != strings.ToUpper(errorLevel) ||
		!isRedactedDiagnostic(fields[2]) {
		t.Fatalf("unexpected text diagnostic: %q", output)
	}
}

// assertRootLogfmtDiagnostic expects level, ts and a quoted msg as the leading logfmt pairs.
func assertRootLogfmtDiagnostic(t *testing.T, output []byte) {
	t.Helper()
	fields := strings.SplitN(diagnosticLine(t, output), " ", 3)
	if len(fields) != 3 || fields[0] != "level="+errorLevel ||
		len(fields[1]) <= len("ts=") || !strings.HasPrefix(fields[1], "ts=") ||
		!strings.HasPrefix(fields[2], `msg="`) || !isRedactedDiagnostic(fields[2]) {
		t.Fatalf("unexpected logfmt diagnostic: %q", output)
	}
}

// diagnosticLine rejects JSON so a format falling back to the JSON encoder fails.
func diagnosticLine(t *testing.T, output []byte) string {
	t.Helper()
	line := strings.TrimSuffix(string(output), "\n")
	if line == "" || strings.Contains(line, "\n") || json.Valid([]byte(line)) {
		t.Fatalf("want one non-JSON diagnostic line, stderr: %q", output)
	}
	return line
}

func isRedactedDiagnostic(msg string) bool {
	return strings.Contains(msg, diagnosticCanary) && !strings.Contains(msg, tokenCanary)
}

func rootDiagnosticChild(t *testing.T) *exec.Cmd {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return &exec.Cmd{
		Path: executable,
		Args: []string{executable, "-test.run=^TestRootDiagnosticStream$"},
	}
}

// setOrUnsetEnv treats an empty value as unset; t.Setenv restores the original afterwards.
func setOrUnsetEnv(t *testing.T, key, value string) {
	t.Helper()
	t.Setenv(key, value)
	if value == "" {
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}
