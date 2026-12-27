package cmd

import (
	"github.com/devsy-org/providers/lib/cli"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	return cli.Root("azure")
}

func Execute() {
	cli.Execute(BuildRoot())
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
