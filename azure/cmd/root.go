package cmd

import (
	"errors"
	"os"
	"os/exec"

	"github.com/devsy-org/devsy/logging"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
)

// NewRootCmd returns a new root command.
func NewRootCmd() *cobra.Command {
	azureCmd := &cobra.Command{
		Use:           "devsy-provider-azure",
		Short:         "azure Provider commands",
		SilenceErrors: true,
		SilenceUsage:  true,

		PersistentPreRunE: func(cobraCmd *cobra.Command, args []string) error {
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

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	rootCmd := BuildRoot()

	err := rootCmd.Execute()
	if err != nil {
		if exitErr, ok := err.(*ssh.ExitError); ok {
			os.Exit(exitErr.ExitStatus())
		}

		if exitErr, ok := err.(*exec.ExitError); ok {
			if len(exitErr.Stderr) > 0 {
				log.Error(string(exitErr.Stderr))
			}

			os.Exit(exitErr.ExitCode())
		}

		log.Fatal(err)
	}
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

	return rootCmd
}
