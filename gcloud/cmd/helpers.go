package cmd

import (
	"context"

	"github.com/devsy-org/providers/gcloud/pkg/gcloud"
	"github.com/devsy-org/providers/gcloud/pkg/options"
	"github.com/devsy-org/providers/lib/machine"
)

func withGCloudClient(
	ctx context.Context,
	opts *options.Options,
	fn func(ctx context.Context, c *gcloud.Client) error,
) error {
	client, err := gcloud.NewClient(ctx, opts.Project, opts.Zone)
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	return fn(ctx, client)
}

func newEngine(client *gcloud.Client, opts *options.Options) *machine.Engine {
	return gcloud.NewEngine(
		&gcloud.Driver{Client: client, Name: opts.MachineID},
		opts.MachineFolder,
	)
}
