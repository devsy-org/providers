package cmd

import (
	"github.com/devsy-org/providers/lib/cli"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	return cli.Root("kubernetes")
}

func Execute() {
	cli.ExecuteWithoutSignals(BuildRoot())
}

// BuildRoot creates a new root command from the provider.
func BuildRoot() *cobra.Command {
	rootCmd := NewRootCmd()
	rootCmd.AddCommand(NewStartCmd())
	rootCmd.AddCommand(NewStopCmd())
	rootCmd.AddCommand(NewDeleteCmd())
	rootCmd.AddCommand(NewRunCmd())
	rootCmd.AddCommand(NewFindCmd())
	rootCmd.AddCommand(NewCommandCmd())
	rootCmd.AddCommand(NewTargetArchitectureCmd())
	return rootCmd
}
