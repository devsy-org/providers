package cmd

import (
	"github.com/devsy-org/providers/incus/pkg/provider"
	"github.com/devsy-org/providers/lib/cli"
	"github.com/spf13/cobra"
)

func commands() []*cobra.Command {
	return append(cli.MachineCommands(provider.NewEngine),
		cli.Command("init", "Check that the provider can be used", provider.Check),
		cli.Command("command", "Run a command on the machine", provider.Command),
	)
}
