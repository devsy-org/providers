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
	azureCmd := &cobra.Command{
		Use:           "devsy-provider-azure",
		Short:         "azure Provider commands",
		SilenceErrors: true,
		SilenceUsage:  true,

		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := providerLogConfig()
			if err != nil {
				log.Init(log.Config{DefaultLevel: log.LevelInfoName, Format: "json"})
				return err
			}
			log.Init(cfg)

			return nil
		},
	}

	return azureCmd
}

// providerLogConfig keeps the pre-rollout DEVSY_DEBUG=true switch working, since Core
// still exports it to providers. An explicit DEVSY_LOG_LEVEL always wins.
func providerLogConfig() (log.Config, error) {
	level := os.Getenv("DEVSY_LOG_LEVEL")
	if level == "" && os.Getenv("DEVSY_DEBUG") == "true" {
		level = log.LevelDebugName
	}
	cfg, invalid := logging.ResolveProvider(level, os.Getenv("DEVSY_LOG_FORMAT"))
	if invalid.Level {
		return log.Config{}, errors.New("invalid DEVSY_LOG_LEVEL")
	}
	if invalid.Format {
		return log.Config{}, errors.New("invalid DEVSY_LOG_FORMAT")
	}

	return log.Config{
		Level:        logging.LevelName(cfg.Level),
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

// BuildRoot creates a new root command.
func BuildRoot() *cobra.Command {
	rootCmd := NewRootCmd()

	rootCmd.AddCommand(NewInitCmd())
	rootCmd.AddCommand(NewCreateCmd())
	rootCmd.AddCommand(NewDeleteCmd())
	rootCmd.AddCommand(NewCommandCmd())
	rootCmd.AddCommand(NewStartCmd())
	rootCmd.AddCommand(NewStopCmd())
	rootCmd.AddCommand(NewStatusCmd())
	rootCmd.AddCommand(NewLeftoversCmd())

	return rootCmd
}
