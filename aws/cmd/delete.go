package cmd

import (
	"context"

	"github.com/devsy-org/providers/aws/pkg/aws"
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
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			awsProvider, err := aws.NewProvider(cobraCmd.Context(), true)
			if err != nil {
				return err
			}

			return cmd.Run(cobraCmd.Context(), awsProvider)
		},
	}
}

func (cmd *DeleteCmd) Run(ctx context.Context, providerAws *aws.AwsProvider) error {
	return aws.NewEngine(providerAws).Delete(ctx)
}
