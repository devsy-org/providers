package cmd

import (
	"github.com/devsy-org/providers/lima/pkg/lima"
	"github.com/devsy-org/providers/lima/pkg/options"
	"github.com/spf13/cobra"
)

func NewStartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start a Lima VM",
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts, err := options.FromEnv(true)
			if err != nil {
				return err
			}
			return lima.NewClient(opts.LimactlPath).Start(cmd.Context(), opts.MachineID)
		},
	}
}
