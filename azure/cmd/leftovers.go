package cmd

import (
	"os"

	"github.com/devsy-org/providers/azure/pkg/azure"
	"github.com/spf13/cobra"
)

func NewLeftoversCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "leftovers",
		Short:  "List every virtual machine in the resource group named for Devsy",
		Hidden: true,
		RunE: func(cobraCmd *cobra.Command, _ []string) error {
			azureProvider, err := azure.NewProvider()
			if err != nil {
				return err
			}
			return azure.NewEngine(azureProvider).Leftovers(cobraCmd.Context(), os.Stdout)
		},
	}
}
