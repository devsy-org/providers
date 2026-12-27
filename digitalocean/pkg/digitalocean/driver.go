package digitalocean

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/digitalocean/godo"
)

const (
	volumePrefix  = "volume:"
	dropletPrefix = "droplet:"
	machinePrefix = "devsy-"
	statusActive  = "active"
	sharedTag     = "devsy"
	attemptPrefix = "devsy-attempt-"
)

type API interface {
	Droplets(ctx context.Context, name string) ([]godo.Droplet, error)
	CreateDroplet(ctx context.Context, req *godo.DropletCreateRequest) error
	DeleteDroplet(ctx context.Context, id int) error
	Volumes(ctx context.Context, name string) ([]godo.Volume, error)
	CreateVolume(ctx context.Context, req *godo.VolumeCreateRequest) (*godo.Volume, error)
	DetachVolume(ctx context.Context, volumeID string, dropletID int) error
	DeleteVolume(ctx context.Context, id string) error
	AllDroplets(ctx context.Context) ([]godo.Droplet, error)
	AllVolumes(ctx context.Context) ([]godo.Volume, error)
}

type Driver struct {
	API        API
	Request    func() (*godo.DropletCreateRequest, error)
	Name       string
	Region     string
	DiskSizeGB int64
	Backoff    machine.Backoff
}

var (
	_ machine.Driver = (*Driver)(nil)
	_ machine.Lister = (*Driver)(nil)
	_ machine.Marker = (*Driver)(nil)
)

func (d *Driver) MarksAttempts() {}

func (d *Driver) Find(ctx context.Context) ([]machine.Instance, error) {
	volumes, err := d.volumes(ctx)
	if err != nil {
		return nil, err
	}
	droplets, err := d.droplets(ctx)
	if err != nil {
		return nil, err
	}
	if len(volumes) == 0 && len(droplets) == 0 {
		return nil, nil
	}
	instance := machine.Instance{State: machine.StateStopped}
	if len(volumes) > 0 {
		instance.ID = volumePrefix + volumes[0].ID
		instance.Created = volumes[0].CreatedAt
		instance.Attempt = attemptOf(volumes[0].Tags)
	} else {
		instance.ID = dropletPrefix + strconv.Itoa(droplets[0].ID)
		instance.Attempt = attemptOf(droplets[0].Tags)
	}
	for _, droplet := range droplets {
		if droplet.Status != statusActive {
			instance.State = machine.StateStarting
			break
		}
		instance.State = machine.StateRunning
	}
	return []machine.Instance{instance}, nil
}

func (d *Driver) Create(ctx context.Context, tx *machine.Tx) error {
	volume, err := d.API.CreateVolume(ctx, &godo.VolumeCreateRequest{
		Region:          d.Region,
		Name:            d.Name,
		SizeGigaBytes:   d.DiskSizeGB,
		FilesystemType:  "ext4",
		FilesystemLabel: "Devsy Data",
		Tags:            tagsFor(tx.Attempt()),
	})
	if err != nil {
		return fmt.Errorf("create volume: %w", err)
	}
	if err := tx.Record(
		machine.Resource{Kind: machine.KindInstance, ID: volumePrefix + volume.ID},
	); err != nil {
		return err
	}
	return d.createDroplet(ctx, volume.ID, tx.Attempt())
}

func (d *Driver) Start(ctx context.Context, instance machine.Instance) error {
	volumeID, ok := strings.CutPrefix(instance.ID, volumePrefix)
	if !ok {
		return fmt.Errorf("machine %s has no volume to start from", d.Name)
	}
	return d.createDroplet(ctx, volumeID, instance.Attempt)
}

func (d *Driver) Stop(ctx context.Context, _ machine.Instance) error {
	return d.deleteDroplets(ctx)
}

func (d *Driver) Delete(ctx context.Context, instance machine.Instance) error {
	volumes, err := d.volumes(ctx)
	if err != nil {
		return err
	}
	droplets, err := d.droplets(ctx)
	if err != nil {
		return err
	}
	if instance.Attempt != "" {
		if droplets, err = ownedParts(instance, volumes, droplets); err != nil {
			return err
		}
	}
	var errs []error
	for i := range volumes {
		errs = append(errs, d.deleteVolume(ctx, &volumes[i]))
	}
	for _, droplet := range droplets {
		errs = append(errs, d.deleteDroplet(ctx, droplet.ID))
	}
	return errors.Join(errs...)
}

func ownedParts(
	instance machine.Instance,
	volumes []godo.Volume,
	droplets []godo.Droplet,
) ([]godo.Droplet, error) {
	var attached []int
	total := len(droplets)
	for _, volume := range volumes {
		if attemptOf(volume.Tags) != instance.Attempt {
			return nil, fmt.Errorf("volume %s: %w", volume.ID, machine.ErrNotMine)
		}
		attached = append(attached, volume.DropletIDs...)
	}
	owned := slices.DeleteFunc(droplets, func(droplet godo.Droplet) bool {
		return attemptOf(droplet.Tags) != instance.Attempt && !slices.Contains(attached, droplet.ID)
	})
	if len(volumes) == 0 && total > 0 && len(owned) == 0 {
		return nil, fmt.Errorf("%s: %w", instance.ID, machine.ErrNotMine)
	}
	return owned, nil
}

func tagsFor(attempt string) []string {
	if attempt == "" {
		return []string{sharedTag}
	}
	return []string{sharedTag, attemptPrefix + attempt}
}

func attemptOf(tags []string) string {
	for _, tag := range tags {
		if attempt, ok := strings.CutPrefix(tag, attemptPrefix); ok {
			return attempt
		}
	}
	return ""
}

func (d *Driver) List(ctx context.Context) ([]machine.Owned, error) {
	volumes, err := d.API.AllVolumes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list volumes: %w", err)
	}
	droplets, err := d.API.AllDroplets(ctx)
	if err != nil {
		return nil, fmt.Errorf("list droplets: %w", err)
	}
	var out []machine.Owned
	for _, volume := range volumes {
		if strings.HasPrefix(volume.Name, machinePrefix) {
			out = append(out, machine.Owned{
				MachineID: volume.Name,
				ID:        volumePrefix + volume.ID,
				State:     "volume",
				Created:   volume.CreatedAt,
			})
		}
	}
	for _, droplet := range droplets {
		if strings.HasPrefix(droplet.Name, machinePrefix) {
			out = append(out, machine.Owned{
				MachineID: droplet.Name,
				ID:        dropletPrefix + strconv.Itoa(droplet.ID),
				State:     droplet.Status,
			})
		}
	}
	return out, nil
}

func (d *Driver) createDroplet(ctx context.Context, volumeID, attempt string) error {
	req, err := d.Request()
	if err != nil {
		return err
	}
	req.Tags = tagsFor(attempt)
	req.Volumes = append(req.Volumes, godo.DropletCreateVolume{ID: volumeID})
	if err := d.API.CreateDroplet(ctx, req); err != nil {
		return fmt.Errorf("create droplet: %w", err)
	}
	return nil
}

func (d *Driver) deleteDroplets(ctx context.Context) error {
	droplets, err := d.droplets(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, droplet := range droplets {
		errs = append(errs, d.deleteDroplet(ctx, droplet.ID))
	}
	return errors.Join(errs...)
}

func (d *Driver) deleteDroplet(ctx context.Context, id int) error {
	if err := d.API.DeleteDroplet(ctx, id); err != nil && !IsNotFound(err) {
		return fmt.Errorf("delete droplet %d: %w", id, err)
	}
	return nil
}

func (d *Driver) deleteVolume(ctx context.Context, volume *godo.Volume) error {
	for _, dropletID := range volume.DropletIDs {
		if err := d.API.DetachVolume(ctx, volume.ID, dropletID); err != nil && !IsNotFound(err) {
			return fmt.Errorf("detach volume: %w", err)
		}
	}
	if err := d.waitDetached(ctx, volume.ID); err != nil {
		return err
	}
	if err := d.API.DeleteVolume(ctx, volume.ID); err != nil && !IsNotFound(err) {
		return fmt.Errorf("delete volume: %w", err)
	}
	return nil
}

func (d *Driver) waitDetached(ctx context.Context, volumeID string) error {
	spec := machine.WaitSpec{
		What:    "volume " + volumeID + " to detach",
		Timeout: 3 * time.Minute,
		Backoff: d.Backoff,
	}
	return machine.Wait(ctx, spec, func(ctx context.Context) (bool, error) {
		volumes, err := d.API.Volumes(ctx, d.Name)
		if err != nil {
			return false, err
		}
		attached := slices.ContainsFunc(volumes, func(v godo.Volume) bool {
			return v.ID == volumeID && len(v.DropletIDs) > 0
		})
		return !attached, nil
	})
}

func (d *Driver) volumes(ctx context.Context) ([]godo.Volume, error) {
	volumes, err := d.API.Volumes(ctx, d.Name)
	if err != nil {
		return nil, fmt.Errorf("list volumes: %w", err)
	}
	if len(volumes) > 1 {
		return nil, fmt.Errorf(
			"%d volumes are named %s: %w", len(volumes), d.Name, machine.ErrAmbiguous,
		)
	}
	return volumes, nil
}

func (d *Driver) droplets(ctx context.Context) ([]godo.Droplet, error) {
	droplets, err := d.API.Droplets(ctx, d.Name)
	if err != nil {
		return nil, fmt.Errorf("list droplets: %w", err)
	}
	if len(droplets) > 1 {
		return nil, fmt.Errorf(
			"%d droplets are named %s: %w", len(droplets), d.Name, machine.ErrAmbiguous,
		)
	}
	return droplets, nil
}

type notFounder interface{ NotFound() bool }

func IsNotFound(err error) bool {
	if response, ok := errors.AsType[*godo.ErrorResponse](err); ok {
		return response.Response != nil && response.Response.StatusCode == http.StatusNotFound
	}
	var nf notFounder
	return errors.As(err, &nf) && nf.NotFound()
}
