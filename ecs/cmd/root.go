package cmd

import (
	"fmt"

	"github.com/devsy-org/providers/ecs/pkg/version"
	"github.com/devsy-org/providers/lib/cli"
	"github.com/spf13/cobra"
)

// BuildInfo carries version metadata injected at build time.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

func NewRootCmd() *cobra.Command {
	return cli.Root("ecs")
}

func Execute(info BuildInfo) {
	if info.Version != "" {
		version.Version = info.Version
	}
	cli.ExecuteWithoutSignals(BuildRoot(info))
}

// BuildRoot creates a new root command with all subcommands attached.
func BuildRoot(info BuildInfo) *cobra.Command {
	rootCmd := NewRootCmd()
	rootCmd.Version = formatVersion(info)

	rootCmd.AddCommand(NewEntrypointCmd())
	rootCmd.AddCommand(NewTunnelCmd())
	rootCmd.AddCommand(NewFindCmd())
	rootCmd.AddCommand(NewDeleteCmd())
	rootCmd.AddCommand(NewStartCmd())
	rootCmd.AddCommand(NewRunCmd())
	rootCmd.AddCommand(NewCommandCmd())
	rootCmd.AddCommand(NewStopCmd())
	rootCmd.AddCommand(NewTargetArchitectureCmd())
	return rootCmd
}

func formatVersion(info BuildInfo) string {
	v := info.Version
	if v == "" {
		v = version.Version
	}
	if info.Commit != "" && info.Date != "" {
		return fmt.Sprintf("%s (commit %s, built %s)", v, info.Commit, info.Date)
	}
	return v
}
