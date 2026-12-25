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

// NewRootCmd returns a new root command.
func NewRootCmd() *cobra.Command {
	sshCmd := &cobra.Command{
		Use:           "devsy-provider-ssh",
		Short:         "ssh Provider commands",
		SilenceErrors: true,
		SilenceUsage:  true,

		PersistentPreRunE: func(cobraCmd *cobra.Command, args []string) error {
			log.Init(log.Config{DefaultLevel: log.LevelInfoName, Format: "json"})
			cfg, invalid := logging.ResolveProvider(
				providerLogLevel(), os.Getenv(logFormatEnv),
			)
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
		},
	}

	return sshCmd
}

const (
	logLevelEnv  = "DEVSY_LOG_LEVEL"
	logFormatEnv = "DEVSY_LOG_FORMAT"
	debugEnv     = "DEVSY_DEBUG"
)

// providerLogLevel keeps the pre-rollout DEVSY_DEBUG=true switch, which Core
// still exports, as a fallback when DEVSY_LOG_LEVEL is not set.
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

// BuildRoot creates the SSH provider command tree.
func BuildRoot() *cobra.Command {
	rootCmd := NewRootCmd()

	rootCmd.AddCommand(NewInitCmd())
	rootCmd.AddCommand(NewCommandCmd())
	return rootCmd
}
