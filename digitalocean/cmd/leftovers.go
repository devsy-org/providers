package cmd

import (
	"os"

	"github.com/devsy-org/providers/digitalocean/pkg/options"
	"github.com/spf13/cobra"
)

func NewLeftoversCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "leftovers",
		Short:  "List every droplet and volume named for a Devsy machine",
		Hidden: true,
		RunE: func(cobraCmd *cobra.Command, _ []string) error {
			opts, err := options.FromEnv(true)
			if err != nil {
				return err
			}
			return newEngine(opts).Leftovers(cobraCmd.Context(), os.Stdout)
		},
	}
}
