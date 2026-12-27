package cmd

import (
	"github.com/devsy-org/providers/lib/cli"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	return cli.Root("digitalocean")
}

func Execute() {
	cli.Execute(BuildRoot())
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
