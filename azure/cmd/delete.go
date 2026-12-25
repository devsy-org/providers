package cmd

import (
	"context"

	"github.com/devsy-org/providers/azure/pkg/azure"
	"github.com/spf13/cobra"
)

// DeleteCmd holds the cmd flags.
type DeleteCmd struct{}

// NewDeleteCmd defines a command.
func NewDeleteCmd() *cobra.Command {
	cmd := &DeleteCmd{}
	return &cobra.Command{
		Use:   "delete",
		Short: "Delete an instance",
		RunE: func(cobraCmd *cobra.Command, _ []string) error {
			azureProvider, err := azure.NewProvider()
			if err != nil {
				return err
			}

			return cmd.Run(cobraCmd.Context(), azureProvider)
		},
	}
}

// Run runs the command logic.
func (cmd *DeleteCmd) Run(ctx context.Context, providerAzure *azure.AzureProvider) error {
	return azure.NewEngine(providerAzure).Delete(ctx)
}
