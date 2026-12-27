package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/spf13/cobra"
)

func Command(use, short string, run func(ctx context.Context) error) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return run(cmd.Context())
		},
	}
}

type NewEngine func(machineID, folder string) (*machine.Engine, error)

func MachineCommands(newEngine NewEngine) []*cobra.Command {
	command := func(
		use, short string,
		run func(*machine.Engine) func(context.Context) error,
	) *cobra.Command {
		return Command(use, short, func(ctx context.Context) error {
			engine, err := engineFromEnv(newEngine)
			if err != nil {
				return err
			}
			return run(engine)(ctx)
		})
	}
	return []*cobra.Command{
		command("create", "Create a machine", func(e *machine.Engine) func(context.Context) error {
			return e.Create
		}),
		command("delete", "Delete a machine", func(e *machine.Engine) func(context.Context) error {
			return e.Delete
		}),
		command("start", "Start a machine", func(e *machine.Engine) func(context.Context) error {
			return e.Start
		}),
		command("stop", "Stop a machine", func(e *machine.Engine) func(context.Context) error {
			return e.Stop
		}),
		command("status", "Print the machine status", printStatus),
	}
}

func engineFromEnv(newEngine NewEngine) (*machine.Engine, error) {
	id, folder := os.Getenv("MACHINE_ID"), os.Getenv("MACHINE_FOLDER")
	if id == "" || folder == "" {
		return nil, errors.New("MACHINE_ID and MACHINE_FOLDER must be set")
	}
	return newEngine(id, folder)
}

func printStatus(engine *machine.Engine) func(context.Context) error {
	return func(ctx context.Context) error {
		status, err := engine.Status(ctx)
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(os.Stdout, status)
		return err
	}
}
