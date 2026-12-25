package cmd

import (
	"os"

	"github.com/devsy-org/providers/aws/pkg/aws"
	"github.com/spf13/cobra"
)

func NewLeftoversCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "leftovers",
		Short:  "List every instance in this region that carries the Devsy tag",
		Hidden: true,
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			awsProvider, err := aws.NewProvider(cobraCmd.Context(), false)
			if err != nil {
				return err
			}
			return aws.NewEngine(awsProvider).Leftovers(cobraCmd.Context(), os.Stdout)
		},
	}
}
