package cmd

import (
	"context"
	"os"

	"github.com/devsy-org/providers/gcloud/pkg/gcloud"
	"github.com/devsy-org/providers/gcloud/pkg/options"
	"github.com/spf13/cobra"
)

func NewLeftoversCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "leftovers",
		Short:  "List every instance in this zone named for a Devsy machine",
		Hidden: true,
		RunE: func(cobraCmd *cobra.Command, _ []string) error {
			opts, err := options.FromEnv(false, false)
			if err != nil {
				return err
			}
			return withGCloudClient(
				cobraCmd.Context(),
				opts,
				func(ctx context.Context, c *gcloud.Client) error {
					return newEngine(c, opts).Leftovers(ctx, os.Stdout)
				},
			)
		},
	}
}
