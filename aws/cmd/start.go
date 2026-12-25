package cmd

import (
	"context"

	"github.com/devsy-org/providers/aws/pkg/aws"
	"github.com/spf13/cobra"
)

// StartCmd holds the cmd flags.
type StartCmd struct{}

// NewStartCmd defines a command.
func NewStartCmd() *cobra.Command {
	cmd := &StartCmd{}
	return &cobra.Command{
		Use:   "start",
		Short: "Start an instance",
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			awsProvider, err := aws.NewProvider(cobraCmd.Context(), true)
			if err != nil {
				return err
			}

			return cmd.Run(cobraCmd.Context(), awsProvider)
		},
	}
}

func (cmd *StartCmd) Run(ctx context.Context, providerAws *aws.AwsProvider) error {
	return aws.NewEngine(providerAws).Start(ctx)
}
