package cli

import (
	"errors"
	"os"
	"os/exec"

	"github.com/devsy-org/devsy/logging"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/spf13/cobra"
)

func Root(provider string, commands ...*cobra.Command) *cobra.Command {
	root := &cobra.Command{
		Use:           "devsy-provider-" + provider,
		Short:         provider + " provider commands",
		SilenceErrors: true,
		SilenceUsage:  true,
		PersistentPreRunE: func(*cobra.Command, []string) error {
			return initLogging()
		},
	}
	root.AddCommand(commands...)
	return root
}

func Execute(root *cobra.Command) {
	machine.Shell{
		Fatal:  fatal,
		Errorf: log.Errorf,
		Debugf: log.Debugf,
		Stderr: stderr,
	}.Run(root.ExecuteContext)
	_ = log.Sync()
}

func fatal(err error) {
	log.Errorf("%v", err)
	_ = log.Sync()
}

func stderr(err error) []byte {
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.Stderr
	}
	return nil
}

func initLogging() error {
	config, err := loggingConfig(os.Getenv)
	log.Init(config)
	return err
}

func loggingConfig(getenv func(string) string) (log.Config, error) {
	fallback := log.Config{DefaultLevel: log.LevelInfoName, Format: "json"}
	level := getenv("DEVSY_LOG_LEVEL")
	if level == "" && getenv("DEVSY_DEBUG") == "true" {
		level = log.LevelDebugName
	}
	resolved, invalid := logging.ResolveProvider(level, getenv("DEVSY_LOG_FORMAT"))
	if invalid.Level {
		return fallback, errors.New(
			"invalid DEVSY_LOG_LEVEL: expected error, warn, info, debug, or trace",
		)
	}
	if invalid.Format {
		return fallback, errors.New(
			"invalid DEVSY_LOG_FORMAT: expected auto, json, text, plain, or logfmt",
		)
	}
	return log.Config{
		Level:        logging.LevelName(resolved.Level),
		DefaultLevel: log.LevelInfoName,
		Format:       string(resolved.Format),
	}, nil
}
