package digitalocean

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/devsy-org/devsy/pkg/client"
	"github.com/digitalocean/godo"
)

func NewDigitalOcean(token string) *DigitalOcean {
	return &DigitalOcean{
		client: godo.NewFromToken(token),
	}
}

type DigitalOcean struct {
	client *godo.Client
}

func (d *DigitalOcean) Init(ctx context.Context) error {
	_, _, err := d.client.Droplets.List(ctx, &godo.ListOptions{})
	if err != nil {
		return fmt.Errorf("list droplets: %w", err)
	}

	return nil
}

func (d *DigitalOcean) Describe(ctx context.Context, name string) (string, error) {
	droplet, err := d.GetByName(ctx, name)
	if err != nil {
		return "", fmt.Errorf("describe droplet: %w", err)
	} else if droplet == nil {
		return client.DescriptionNotFound, nil
	}

	out, err := json.MarshalIndent(droplet, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal droplet description: %w", err)
	}

	return string(out), nil
}

func (d *DigitalOcean) GetByName(ctx context.Context, name string) (*godo.Droplet, error) {
	droplets, _, err := d.client.Droplets.ListByName(ctx, name, &godo.ListOptions{})
	if err != nil {
		return nil, err
	} else if len(droplets) > 1 {
		return nil, fmt.Errorf("multiple droplets with name %s found", name)
	} else if len(droplets) == 0 {
		return nil, nil
	}

	return &droplets[0], nil
}
