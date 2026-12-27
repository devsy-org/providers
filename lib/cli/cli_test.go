package cli

import (
	"errors"
	"slices"
	"testing"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/spf13/cobra"
)

const jsonFormat = "json"

func TestLoggingConfig(t *testing.T) {
	for name, test := range map[string]struct {
		env           map[string]string
		level, format string
		fails         bool
	}{
		"defaults":     {level: "info", format: jsonFormat},
		"debug switch": {env: map[string]string{"DEVSY_DEBUG": "true"}, level: "debug", format: jsonFormat},
		"level wins": {
			env:   map[string]string{"DEVSY_DEBUG": "true", "DEVSY_LOG_LEVEL": "error"},
			level: "error", format: jsonFormat,
		},
		"bad level":  {env: map[string]string{"DEVSY_LOG_LEVEL": "loud"}, format: jsonFormat, fails: true},
		"bad format": {env: map[string]string{"DEVSY_LOG_FORMAT": "xml"}, format: jsonFormat, fails: true},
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
