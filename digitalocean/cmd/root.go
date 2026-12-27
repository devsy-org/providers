package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/devsy-org/devsy/logging"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/spf13/cobra"
)

// NewRootCmd returns a new root command
func NewRootCmd() *cobra.Command {
	doCmd := &cobra.Command{
		Use:           "devsy-provider-digitalocean",
		Short:         "digitalocean provider commands",
		SilenceErrors: true,
		SilenceUsage:  true,

		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			return initProviderLogging()
		},
	}

	return doCmd
}

func initProviderLogging() error {
	log.Init(log.Config{DefaultLevel: log.LevelInfoName, Format: "json"})

	cfg, invalid := logging.ResolveProvider(providerLogLevel(), os.Getenv("DEVSY_LOG_FORMAT"))
	if invalid.Level {
		return fmt.Errorf("invalid DEVSY_LOG_LEVEL")
	}
	if invalid.Format {
		return fmt.Errorf("invalid DEVSY_LOG_FORMAT")
	}

	log.Init(
		log.Config{
			Level:        logging.LevelName(cfg.Level),
			DefaultLevel: log.LevelInfoName,
			Format:       string(cfg.Format),
		},
	)
	return nil
}

const (
	logLevelEnv = "DEVSY_LOG_LEVEL"
	debugEnv    = "DEVSY_DEBUG"
)

// providerLogLevel keeps the pre-rollout DEVSY_DEBUG=true switch working, since Core
// still exports it to providers. An explicit DEVSY_LOG_LEVEL always wins.
func providerLogLevel() string {
	level := os.Getenv(logLevelEnv)
	if level == "" && os.Getenv(debugEnv) == "true" {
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

// BuildRoot creates a new root command from the
func BuildRoot() *cobra.Command {
	rootCmd := NewRootCmd()

	rootCmd.AddCommand(NewCreateCmd())
	rootCmd.AddCommand(NewStatusCmd())
	rootCmd.AddCommand(NewDeleteCmd())
	rootCmd.AddCommand(NewStartCmd())
	rootCmd.AddCommand(NewStopCmd())
	rootCmd.AddCommand(NewCommandCmd())
	rootCmd.AddCommand(NewInitCmd())
	rootCmd.AddCommand(NewDescribeCmd())
	rootCmd.AddCommand(NewLeftoversCmd())
	return rootCmd
}
