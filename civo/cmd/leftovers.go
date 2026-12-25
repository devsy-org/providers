package cmd

import (
	"os"

	"github.com/devsy-org/providers/civo/pkg/civo"
	"github.com/spf13/cobra"
)

func NewLeftoversCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "leftovers",
		Short:  "List every instance in this region named for a Devsy machine",
		Hidden: true,
		RunE: func(cobraCmd *cobra.Command, _ []string) error {
			civoProvider, err := civo.NewProvider(false)
			if err != nil {
				return err
			}
			return civo.NewEngine(civoProvider).Leftovers(cobraCmd.Context(), os.Stdout)
		},
	}
}
