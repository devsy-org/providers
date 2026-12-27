package cmd

import (
	"context"

	"github.com/devsy-org/providers/civo/pkg/civo"
	"github.com/spf13/cobra"
)

// StopCmd holds the cmd flags.
type StopCmd struct{}

// NewStopCmd defines a command.
func NewStopCmd() *cobra.Command {
	cmd := &StopCmd{}
	stopCmd := &cobra.Command{
		Use:   "stop",
		Short: "Stop an instance",
		RunE: func(cobraCmd *cobra.Command, _ []string) error {
			civoProvider, err := civo.NewProvider(false)
			if err != nil {
				return err
			}

			return cmd.Run(
				cobraCmd.Context(),
				civoProvider,
			)
		},
	}

	return stopCmd
}

// Run runs the command logic.
func (cmd *StopCmd) Run(
	ctx context.Context,
	providerCivo *civo.CivoProvider,
) error {
	return civo.NewEngine(providerCivo).Stop(ctx)
}
