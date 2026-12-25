package cmd

import (
	"context"

	"github.com/devsy-org/providers/aws/pkg/aws"
	"github.com/spf13/cobra"
)

// StopCmd holds the cmd flags.
type StopCmd struct{}

// NewStopCmd defines a command.
func NewStopCmd() *cobra.Command {
	cmd := &StopCmd{}
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop an instance",
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			awsProvider, err := aws.NewProvider(cobraCmd.Context(), false)
			if err != nil {
				return err
			}

			return cmd.Run(cobraCmd.Context(), awsProvider)
		},
	}
}

func (cmd *StopCmd) Run(ctx context.Context, providerAws *aws.AwsProvider) error {
	return aws.StopMachine(ctx, providerAws)
}
