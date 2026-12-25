package cmd

import (
	"errors"
	"os"
	"os/exec"

	"github.com/devsy-org/devsy/logging"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/spf13/cobra"
)

// NewRootCmd returns a new root command.
func NewRootCmd() *cobra.Command {
	gcloudCmd := &cobra.Command{
		Use:           "devsy-provider-gcloud",
		Short:         "gcloud Provider commands",
		SilenceErrors: true,
		SilenceUsage:  true,

		PersistentPreRunE: func(cobraCmd *cobra.Command, args []string) error {
			config, invalid := logging.ResolveProvider(
				logLevelFromEnv(),
				os.Getenv("DEVSY_LOG_FORMAT"),
			)
			if invalid.Level {
				return errors.New("invalid DEVSY_LOG_LEVEL")
			}
			if invalid.Format {
				return errors.New("invalid DEVSY_LOG_FORMAT")
			}

			log.Init(
				log.Config{
					Level:        logging.LevelName(config.Level),
					DefaultLevel: log.LevelInfoName,
					Format:       string(config.Format),
				},
			)

			return nil
		},
	}

	return gcloudCmd
}

// logLevelFromEnv keeps the pre-rollout DEVSY_DEBUG=true switch working, since Core
// still exports it to providers. An explicit DEVSY_LOG_LEVEL always wins.
func logLevelFromEnv() string {
	level := os.Getenv("DEVSY_LOG_LEVEL")
	if level == "" && os.Getenv("DEVSY_DEBUG") == "true" {
		return log.LevelDebugName
	}
	return level
}

// Execute runs the provider with the shared signal and exit code handling.
func Execute() {
	rootCmd := BuildRoot()
	machine.Shell{
		Fatal:  func(err error) { log.Fatal(err) },
		Errorf: log.Errorf,
		Debugf: log.Debugf,
		Stderr: commandStderr,
	}.Run(rootCmd.ExecuteContext)
}

func commandStderr(err error) []byte {
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.Stderr
	}
	return nil
}

// BuildRoot creates a new root command from the available subcommands.
func BuildRoot() *cobra.Command {
	rootCmd := NewRootCmd()

	rootCmd.AddCommand(NewCreateCmd())
	rootCmd.AddCommand(NewStatusCmd())
	rootCmd.AddCommand(NewDeleteCmd())
	rootCmd.AddCommand(NewStartCmd())
	rootCmd.AddCommand(NewStopCmd())
	rootCmd.AddCommand(NewCommandCmd())
	rootCmd.AddCommand(NewTokenCmd())
	rootCmd.AddCommand(NewInitCmd())
	rootCmd.AddCommand(NewDescribeCmd())
	rootCmd.AddCommand(NewLeftoversCmd())
	return rootCmd
}
