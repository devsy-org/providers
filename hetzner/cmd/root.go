package cmd

import (
	"github.com/devsy-org/providers/lib/cli"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	return cli.Root("hetzner")
}

func Execute() {
	cli.Execute(BuildRoot())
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
