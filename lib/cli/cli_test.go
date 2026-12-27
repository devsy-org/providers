package cli

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/spf13/cobra"
)

const (
	jsonFormat = "json"
	textFormat = "text"
	infoLevel  = "info"
	errorLevel = "error"
	levelVar   = "DEVSY_LOG_LEVEL"
	formatVar  = "DEVSY_LOG_FORMAT"
)

func TestLoggingConfig(t *testing.T) {
	for name, test := range map[string]struct {
		env           map[string]string
		level, format string
		fails         bool
	}{
		"defaults":     {level: infoLevel, format: jsonFormat},
		"debug switch": {env: map[string]string{"DEVSY_DEBUG": "true"}, level: "debug", format: jsonFormat},
		"level wins": {
			env:   map[string]string{"DEVSY_DEBUG": "true", levelVar: errorLevel},
			level: errorLevel, format: jsonFormat,
		},
		"bad level":  {env: map[string]string{levelVar: "loud"}, format: jsonFormat, fails: true},
		"bad format": {env: map[string]string{formatVar: "xml"}, format: jsonFormat, fails: true},
	} {
		config, err := loggingConfig(func(key string) string { return test.env[key] })
		if (err != nil) != test.fails || config.Level != test.level ||
			config.Format != test.format {
			t.Errorf("%s: got %+v, %v", name, config, err)
		}
	}
}

func TestRootHoldsTheCommands(t *testing.T) {
	root := Root("demo", &cobra.Command{Use: "init"})
	if root.Use != "devsy-provider-demo" || len(root.Commands()) != 1 {
		t.Errorf("got %q with %d commands", root.Use, len(root.Commands()))
	}
}

func TestMachineCommandsReadTheMachineFromTheEnvironment(t *testing.T) {
	var got []string
	commands := MachineCommands(func(id, folder string) (*machine.Engine, error) {
		got = []string{id, folder}
		return nil, errors.New("stop here")
	})
	if len(commands) != 5 {
		t.Fatalf("got %d commands", len(commands))
	}
	t.Setenv("MACHINE_ID", "box")
	t.Setenv("MACHINE_FOLDER", "folder")
	for _, command := range commands {
		got = nil
		command.SetContext(t.Context())
		err := command.RunE(command, nil)
		if err == nil || !slices.Equal(got, []string{"box", "folder"}) {
			t.Errorf("%s: got %v, %v", command.Use, got, err)
		}
	}
}

func TestEveryLevelAndFormat(t *testing.T) {
	formats := map[string]string{
		"": jsonFormat, "auto": jsonFormat, "json": jsonFormat, "text": textFormat,
		"plain": textFormat, "PlAiN": textFormat, "logfmt": "logfmt",
	}
	for _, level := range []string{"", errorLevel, "warn", infoLevel, "debug", "trace", "TrAcE"} {
		for format, want := range formats {
			env := map[string]string{levelVar: level, formatVar: format}
			config, err := loggingConfig(func(key string) string { return env[key] })
			wantLevel := strings.ToLower(level)
			if wantLevel == "" {
				wantLevel = "info"
			}
			if err != nil || config.Level != wantLevel || config.Format != want {
				t.Errorf("level %q format %q: got %+v, %v", level, format, config, err)
			}
		}
	}
}

func TestInvalidValuesAreNotEchoed(t *testing.T) {
	const secret = "secret-value-canary"
	for _, key := range []string{levelVar, formatVar} {
		_, err := loggingConfig(func(asked string) string {
			if asked == key {
				return secret
			}
			return ""
		})
		if err == nil || strings.Contains(err.Error(), secret) {
			t.Errorf("%s: %v", key, err)
		}
	}
}
