package digitalocean

import (
	"context"

	"github.com/digitalocean/godo"
)

type godoAPI struct{ client *godo.Client }

func (d *DigitalOcean) API() API { return godoAPI{client: d.client} }

func (g godoAPI) Droplets(ctx context.Context, name string) ([]godo.Droplet, error) {
	droplets, _, err := g.client.Droplets.ListByName(ctx, name, &godo.ListOptions{PerPage: 200})
	return droplets, err
}

func (g godoAPI) CreateDroplet(ctx context.Context, req *godo.DropletCreateRequest) error {
	_, _, err := g.client.Droplets.Create(ctx, req)
	return err
}

func (g godoAPI) DeleteDroplet(ctx context.Context, id int) error {
	_, err := g.client.Droplets.Delete(ctx, id)
	return err
}

func (g godoAPI) Volumes(ctx context.Context, name string) ([]godo.Volume, error) {
	volumes, _, err := g.client.Storage.ListVolumes(ctx, &godo.ListVolumeParams{Name: name})
	return volumes, err
}

func (g godoAPI) CreateVolume(
	ctx context.Context,
	req *godo.VolumeCreateRequest,
) (*godo.Volume, error) {
	volume, _, err := g.client.Storage.CreateVolume(ctx, req)
	return volume, err
}

func (g godoAPI) DetachVolume(ctx context.Context, volumeID string, dropletID int) error {
	_, _, err := g.client.StorageActions.DetachByDropletID(ctx, volumeID, dropletID)
	return err
}

func (g godoAPI) DeleteVolume(ctx context.Context, id string) error {
	_, err := g.client.Storage.DeleteVolume(ctx, id)
	return err
}

func (g godoAPI) AllDroplets(ctx context.Context) ([]godo.Droplet, error) {
	return allPages(func(opts *godo.ListOptions) ([]godo.Droplet, *godo.Response, error) {
		return g.client.Droplets.List(ctx, opts)
	})
}

func (g godoAPI) AllVolumes(ctx context.Context) ([]godo.Volume, error) {
	return allPages(func(opts *godo.ListOptions) ([]godo.Volume, *godo.Response, error) {
		return g.client.Storage.ListVolumes(ctx, &godo.ListVolumeParams{ListOptions: opts})
	})
}

func allPages[T any](
	list func(opts *godo.ListOptions) ([]T, *godo.Response, error),
) ([]T, error) {
	opts := &godo.ListOptions{Page: 1, PerPage: 200}
	var out []T
	for {
		page, response, err := list(opts)
		if err != nil {
			return nil, err
		}
		out = append(out, page...)
		if response == nil || response.Links == nil || response.Links.IsLastPage() {
			return out, nil
		}
		opts.Page++
	}
}
