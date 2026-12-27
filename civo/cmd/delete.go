package cmd

import (
	"context"

	"github.com/devsy-org/providers/civo/pkg/civo"
	"github.com/spf13/cobra"
)

// DeleteCmd holds the cmd flags.
type DeleteCmd struct{}

// NewDeleteCmd defines a command.
func NewDeleteCmd() *cobra.Command {
	cmd := &DeleteCmd{}
	deleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete an instance",
		RunE: func(cobraCmd *cobra.Command, _ []string) error {
			civoProvider, err := civo.NewProvider(true)
			if err != nil {
				return err
			}

			return cmd.Run(
				cobraCmd.Context(),
				civoProvider,
			)
		},
	}

	return deleteCmd
}

// Run runs the command logic.
func (cmd *DeleteCmd) Run(
	ctx context.Context,
	providerCivo *civo.CivoProvider,
) error {
	return civo.NewEngine(providerCivo).Delete(ctx)
}
