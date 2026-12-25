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
	awsCmd := &cobra.Command{
		Use:           "devsy-provider-aws",
		Short:         "aws Provider commands",
		SilenceErrors: true,
		SilenceUsage:  true,

		PersistentPreRunE: func(cobraCmd *cobra.Command, args []string) error {
			cfg, err := loggingConfigFromEnv()
			if err != nil {
				log.Init(log.Config{DefaultLevel: log.LevelInfoName, Format: "json"})
				return err
			}
			log.Init(cfg)

			return nil
		},
	}

	return awsCmd
}

// loggingConfigFromEnv keeps the pre-rollout DEVSY_DEBUG=true switch working, since Core
// still exports it to providers. An explicit DEVSY_LOG_LEVEL always wins.
func loggingConfigFromEnv() (log.Config, error) {
	level := os.Getenv("DEVSY_LOG_LEVEL")
	if level == "" && os.Getenv("DEVSY_DEBUG") == "true" {
		level = log.LevelDebugName
	}
	return loggingConfig(level, os.Getenv("DEVSY_LOG_FORMAT"))
}

func loggingConfig(level, format string) (log.Config, error) {
	cfg, invalid := logging.ResolveProvider(level, format)
	if invalid.Level {
		return log.Config{}, errors.New("invalid DEVSY_LOG_LEVEL")
	}
	if invalid.Format {
		return log.Config{}, errors.New("invalid DEVSY_LOG_FORMAT")
	}
	if level != "" {
		level = logging.LevelName(cfg.Level)
	}
	return log.Config{
		Level:        level,
		DefaultLevel: log.LevelInfoName,
		Format:       string(cfg.Format),
	}, nil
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

// BuildRoot creates a new root command from the.
func BuildRoot() *cobra.Command {
	rootCmd := NewRootCmd()

	rootCmd.AddCommand(NewInitCmd())
	rootCmd.AddCommand(NewCreateCmd())
	rootCmd.AddCommand(NewDeleteCmd())
	rootCmd.AddCommand(NewCommandCmd())
	rootCmd.AddCommand(NewStartCmd())
	rootCmd.AddCommand(NewStopCmd())
	rootCmd.AddCommand(NewStatusCmd())
	rootCmd.AddCommand(NewDescribeCmd())
	rootCmd.AddCommand(NewLeftoversCmd())

	return rootCmd
}
