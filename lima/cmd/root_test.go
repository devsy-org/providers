package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/devsy-org/devsy/pkg/log"
	"go.uber.org/zap/zapcore"
)

const testErrorLevel = "error"

// pkg/log maps "trace" to the zap level just below Debug and has no trace helper.
const testTraceLevel = zapcore.DebugLevel - 1

func TestLoggerLevelsAndRedaction(t *testing.T) {
	for _, tc := range []struct {
		level string
		want  string
	}{
		{"", "info,warn,error"},
		{testErrorLevel, testErrorLevel},
		{"warn", "warn,error"},
		{"info", "info,warn,error"},
		{"debug", "debug,info,warn,error"},
		{"trace", "trace,debug,info,warn,error"},
		{"TrAcE", "trace,debug,info,warn,error"},
	} {
		t.Run(tc.level, func(t *testing.T) {
			clearDevsyDebug(t)
			t.Setenv("DEVSY_LOG_LEVEL", tc.level)
			t.Setenv("DEVSY_LOG_FORMAT", "auto")
			t.Setenv("LIMA_TEST_SECRET", "secret-canary-123")
			if err := NewRootCmd().PersistentPreRunE(nil, nil); err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			remove := log.AddSink(&output)
			defer remove()
			// Sink writes are synchronous; log.Sync is skipped because it fails
			// when stderr is a pipe.
			logger := log.Underlying()
			logger.Log(testTraceLevel, "trace secret-canary-123")
			logger.Debug("debug secret-canary-123")
			logger.Info("info secret-canary-123")
			logger.Warn("warn secret-canary-123")
			logger.Error("error secret-canary-123")
			levels := assertRedactedDiagnostics(t, output.Bytes())
			if got := strings.Join(levels, ","); got != tc.want {
				t.Fatalf("levels = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLoggerDebugFallback(t *testing.T) {
	const (
		unset     = "<unset>"
		debugOn   = "true"
		fromDebug = "debug,info,warn,error"
		fromInfo  = "info,warn,error"
	)
	for _, tc := range []struct {
		name, level, debug, want string
	}{
		{"debug without level", unset, debugOn, fromDebug},
		{"debug with empty level", "", debugOn, fromDebug},
		{"level wins over debug", log.LevelInfoName, debugOn, fromInfo},
		{"non-true debug ignored", unset, "1", fromInfo},
		{"both unset", unset, unset, fromInfo},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setOrUnsetEnv(t, "DEVSY_LOG_LEVEL", tc.level, unset)
			setOrUnsetEnv(t, "DEVSY_DEBUG", tc.debug, unset)
			t.Setenv("DEVSY_LOG_FORMAT", "json")
			if err := NewRootCmd().PersistentPreRunE(nil, nil); err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(emittedLevels(t), ","); got != tc.want {
				t.Fatalf("levels = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLoggerFormats(t *testing.T) {
	for _, format := range []string{"", "auto", "AUTO", "json", "JSON", "text", "plain", "PLAIN", "logfmt", "LOGFMT"} {
		t.Run(format, func(t *testing.T) {
			clearDevsyDebug(t)
			t.Setenv("DEVSY_LOG_LEVEL", "info")
			t.Setenv("DEVSY_LOG_FORMAT", format)
			if err := NewRootCmd().PersistentPreRunE(nil, nil); err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			remove := log.AddSink(&output)
			defer remove()
			log.Info("format canary")
			if !strings.Contains(output.String(), "format canary") {
				t.Fatalf("missing message in %q", output.String())
			}
			wantJSON := format == "" || strings.EqualFold(format, "auto") ||
				strings.EqualFold(format, "json")
			if json.Valid(bytes.TrimSpace(output.Bytes())) != wantJSON {
				t.Fatalf("unexpected format for %s: %q", format, output.String())
			}
		})
	}
}

func TestLoggerRejectsWhitespace(t *testing.T) {
	for _, key := range []string{"DEVSY_LOG_LEVEL", "DEVSY_LOG_FORMAT"} {
		t.Run(key, func(t *testing.T) {
			clearDevsyDebug(t)
			t.Setenv("DEVSY_LOG_LEVEL", "")
			t.Setenv("DEVSY_LOG_FORMAT", "")
			t.Setenv(key, " info ")
			if err := NewRootCmd().PersistentPreRunE(nil, nil); err == nil {
				t.Fatal("whitespace-padded configuration was accepted")
			}
		})
	}
}

func TestInvalidLoggerConfigStopsCommand(t *testing.T) {
	if os.Getenv("LIMA_TEST_INVALID_CONFIG") == "1" {
		Execute()
		return
	}
	for _, key := range []string{"DEVSY_LOG_LEVEL", "DEVSY_LOG_FORMAT"} {
		t.Run(key, func(t *testing.T) {
			clearDevsyDebug(t)
			command := invalidLoggerFixture(t)
			command.Env = append(
				os.Environ(),
				"LIMA_TEST_INVALID_CONFIG=1",
				"DEVSY_LOG_LEVEL=",
				"DEVSY_LOG_FORMAT=",
				key+"=secret-invalid-value",
			)
			var stdout, stderr bytes.Buffer
			command.Stdout = &stdout
			command.Stderr = &stderr
			if err := command.Run(); err == nil {
				t.Fatal("invalid configuration succeeded")
			}
			if stdout.Len() != 0 || strings.Contains(stderr.String(), "secret-invalid-value") {
				t.Fatalf("unexpected output: stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
			assertInvalidConfig(t, stderr.Bytes(), key)
		})
	}
}

func assertRedactedDiagnostics(t *testing.T, output []byte) []string {
	t.Helper()
	var levels []string
	for line := range bytes.SplitSeq(bytes.TrimSpace(output), []byte("\n")) {
		var record struct {
			Timestamp string `json:"ts"`
			Level     string `json:"level"`
			Message   string `json:"msg"`
		}
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatalf("invalid JSON log: %v", err)
		}
		if record.Timestamp == "" || !strings.Contains(record.Message, "***") ||
			strings.Contains(record.Message, "secret-canary-123") {
			t.Fatalf("invalid or unredacted record: %+v", record)
		}
		if record.Level == testTraceLevel.String() {
			record.Level = log.LevelTraceName
		}
		levels = append(levels, record.Level)
	}
	return levels
}

func assertInvalidConfig(t *testing.T, stderr []byte, key string) {
	t.Helper()
	var record struct {
		Level   string `json:"level"`
		Message string `json:"msg"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(stderr), &record); err != nil {
		t.Fatalf("invalid error record: %v: %q", err, stderr)
	}
	if record.Level != testErrorLevel || !strings.Contains(record.Message, key) {
		t.Fatalf("unexpected error record: %+v", record)
	}
}

func invalidLoggerFixture(t *testing.T) *exec.Cmd {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return &exec.Cmd{
		Path: executable,
		Args: []string{
			executable,
			"-test.run=^TestInvalidLoggerConfigStopsCommand$",
			"--",
			"create",
		},
	}
}

func setOrUnsetEnv(t *testing.T, key, value, unset string) {
	t.Helper()
	// t.Setenv first so the original value is restored after the test.
	t.Setenv(key, value)
	if value == unset {
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

// clearDevsyDebug drops an inherited DEVSY_DEBUG so a developer's shell cannot change
// the resolved level; the child process in TestInvalidLoggerConfigStopsCommand inherits it too.
func clearDevsyDebug(t *testing.T) {
	t.Helper()
	setOrUnsetEnv(t, "DEVSY_DEBUG", "", "")
}

func emittedLevels(t *testing.T) []string {
	t.Helper()
	var output bytes.Buffer
	remove := log.AddSink(&output)
	defer remove()
	const message = "fallback"
	logger := log.Underlying()
	logger.Log(testTraceLevel, message)
	logger.Debug(message)
	logger.Info(message)
	logger.Warn(message)
	logger.Error(message)
	var levels []string
	for line := range bytes.SplitSeq(bytes.TrimSpace(output.Bytes()), []byte("\n")) {
		var record struct {
			Level string `json:"level"`
		}
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatalf("invalid JSON log: %v: %q", err, line)
		}
		if record.Level == testTraceLevel.String() {
			record.Level = log.LevelTraceName
		}
		levels = append(levels, record.Level)
	}
	return levels
}
