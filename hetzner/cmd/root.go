package cmd

import (
	"context"
	"errors"
	"os"
	"os/exec"

	"github.com/devsy-org/devsy/logging"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:           "devsy-provider-hetzner",
		Short:         "hetzner provider commands",
		SilenceErrors: true,
		SilenceUsage:  true,

		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			return initProviderLogging()
		},
	}

	return rootCmd
}

func initProviderLogging() error {
	log.Init(log.Config{DefaultLevel: log.LevelInfoName, Format: "json"})

	cfg, invalid := logging.ResolveProvider(providerLogLevel(), os.Getenv("DEVSY_LOG_FORMAT"))
	if invalid.Level {
		return errors.New("invalid DEVSY_LOG_LEVEL")
	}
	if invalid.Format {
		return errors.New("invalid DEVSY_LOG_FORMAT")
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

func providerLogLevel() string {
	level := os.Getenv(logLevelEnv)
	if level == "" && os.Getenv(debugEnv) == "true" {
		return log.LevelDebugName
	}
	return level
}

func Execute() {
	machine.Shell{
		Fatal:  func(err error) { log.Fatal(err) },
		Errorf: log.Errorf,
		Debugf: log.Debugf,
		Stderr: func(err error) []byte {
			if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
				return exitErr.Stderr
			}
			return nil
		},
	}.Run(func(ctx context.Context) error {
		return BuildRoot().ExecuteContext(ctx)
	})
}

func BuildRoot() *cobra.Command {
	rootCmd := NewRootCmd()
	rootCmd.AddCommand(
		NewCreateCmd(),
		NewStatusCmd(),
		NewDeleteCmd(),
		NewStartCmd(),
		NewStopCmd(),
		NewCommandCmd(),
		NewInitCmd(),
		NewDescribeCmd(),
		NewLeftoversCmd(),
	)
	return rootCmd
}
