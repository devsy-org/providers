package cmd

import (
	"github.com/devsy-org/providers/lib/cli"
	"github.com/spf13/cobra"
)

func Execute() {
	cli.Execute(BuildRoot())
}

func BuildRoot() *cobra.Command {
	return cli.Root("incus", commands()...)
}
