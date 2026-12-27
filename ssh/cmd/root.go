package cmd

import (
	"github.com/devsy-org/providers/lib/cli"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	return cli.Root("ssh")
}

func Execute() {
	cli.Execute(BuildRoot())
}

// BuildRoot creates the SSH provider command tree.
func BuildRoot() *cobra.Command {
	rootCmd := NewRootCmd()

	rootCmd.AddCommand(NewInitCmd())
	rootCmd.AddCommand(NewCommandCmd())
	return rootCmd
}
