package hetzner

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

const (
	labelMachine = "devsy-machine"
	labelAttempt = "devsy-attempt"

	volumePrefix = "volume:"
	serverPrefix = "server:"
	kindSSHKey   = "sshkey"
	volumeFormat = "ext4"
)

type Driver struct {
	Client *hcloud.Client

	Name        string
	Location    string
	ServerType  string
	Image       string
	DiskSizeGB  int
	OnMachine   bool
	PublicKey   func() (string, error)
	Ready       func(ctx context.Context, address string) error
	ShutdownFor time.Duration
	Backoff     machine.Backoff
}

var (
	_ machine.Driver          = (*Driver)(nil)
	_ machine.ResourceDeleter = (*Driver)(nil)
	_ machine.StrayFinder     = (*Driver)(nil)
	_ machine.Lister          = (*Driver)(nil)
	_ machine.Marker          = (*Driver)(nil)
	_ machine.RetryClassifier = (*Driver)(nil)
)

func (d *Driver) MarksAttempts() {}

func (d *Driver) Retryable(err error) bool {
	return hcloud.IsError(err, hcloud.ErrorCodeLocked, hcloud.ErrorCodeConflict)
}

func (d *Driver) Find(ctx context.Context) ([]machine.Instance, error) {
	volume, server, err := d.lookup(ctx)
	if err != nil {
		return nil, err
	}
	switch {
	case volume == nil && server == nil:
		return nil, nil
	case volume == nil:
		return []machine.Instance{{
			ID:      serverPrefix + strconv.FormatInt(server.ID, 10),
			State:   serverState(server.Status),
			Created: server.Created,
			Attempt: server.Labels[labelAttempt],
		}}, nil
	}
	instance := machine.Instance{
		ID:      volumePrefix + strconv.FormatInt(volume.ID, 10),
		State:   machine.StateStopped,
		Created: volume.Created,
		Attempt: volume.Labels[labelAttempt],
	}
	if server != nil {
		instance.State = serverState(server.Status)
		if instance.State == machine.StateDeleting {
			instance.State = machine.StateStopping
		}
	}
	return []machine.Instance{instance}, nil
}

func (d *Driver) Create(ctx context.Context, tx *machine.Tx) error {
	publicKey, err := d.PublicKey()
	if err != nil {
		return err
	}
	labels := d.labels(tx.Attempt())
	key, made, err := d.ensureKey(ctx, publicKey, labels)
	if err != nil {
		return err
	}
	if made {
		if err := tx.Record(keyResource(key)); err != nil {
			return err
		}
	}

	result, _, err := d.Client.Volume.Create(ctx, hcloud.VolumeCreateOpts{
		Name:      d.Name,
		Size:      d.DiskSizeGB,
		Location:  &hcloud.Location{Name: d.Location},
		Labels:    labels,
		Automount: new(false),
		Format:    new(volumeFormat),
	})
	if err != nil {
		return d.explain("create volume", err)
	}
	if err := tx.Record(machine.Resource{
		Kind: machine.KindInstance,
		ID:   volumePrefix + strconv.FormatInt(result.Volume.ID, 10),
	}); err != nil {
		return err
	}
	if err := d.wait(ctx, append(result.NextActions, result.Action)...); err != nil {
		return d.explain("create volume", err)
	}
	return d.boot(ctx, bootSpec{
		volume:    result.Volume,
		location:  d.Location,
		key:       key,
		publicKey: publicKey,
	})
}

func (d *Driver) Start(ctx context.Context, _ machine.Instance) error {
	volume, server, err := d.lookup(ctx)
	switch {
	case err != nil:
		return err
	case server != nil:
		return d.powerOn(ctx, server)
	case volume == nil:
		return fmt.Errorf("start %s: %w", d.Name, machine.ErrNotFound)
	}
	return d.replaceServer(ctx, volume)
}

func (d *Driver) Stop(ctx context.Context, _ machine.Instance) error {
	volume, server, err := d.lookup(ctx)
	if err != nil || server == nil {
		return err
	}
	if volume == nil {
		return fmt.Errorf(
			"machine %s has no data volume, so removing its server would lose its files; "+
				"delete the machine instead", d.Name,
		)
	}
	if d.OnMachine || isLocalAddress(address(server)) {
		_, err := d.requestServerDeletion(ctx, server)
		return err
	}
	if server.Status == hcloud.ServerStatusRunning {
		d.shutdown(ctx, server)
	}
	return d.deleteServer(ctx, server)
}

func (d *Driver) Delete(ctx context.Context, instance machine.Instance) error {
	volume, server, err := d.lookup(ctx)
	if err != nil {
		return err
	}
	if err := sameAttempt(instance.Attempt, volume, server); err != nil {
		return err
	}
	if server != nil {
		if err := d.deleteServer(ctx, server); err != nil {
			return err
		}
	}
	if volume != nil {
		return d.deleteVolume(ctx, volume.ID)
	}
	return nil
}

func (d *Driver) DeleteResource(ctx context.Context, resource machine.Resource) error {
	if resource.Kind != kindSSHKey {
		return fmt.Errorf("unknown resource kind %q", resource.Kind)
	}
	id, err := strconv.ParseInt(resource.ID, 10, 64)
	if err != nil {
		return fmt.Errorf("ssh key id %q: %w", resource.ID, err)
	}
	key, _, err := d.Client.SSHKey.GetByID(ctx, id)
	if err != nil || key == nil {
		return err
	}
	if resource.Attempt != "" && key.Labels[labelAttempt] != resource.Attempt {
		return fmt.Errorf("ssh key %d: %w", id, machine.ErrNotMine)
	}
	_, err = d.Client.SSHKey.Delete(ctx, key)
	return ignoreNotFound(err)
}

func (d *Driver) Strays(ctx context.Context) ([]machine.Resource, error) {
	keys, err := d.Client.SSHKey.AllWithOpts(ctx, hcloud.SSHKeyListOpts{ListOpts: d.selector()})
	if err != nil {
		return nil, fmt.Errorf("list ssh keys: %w", err)
	}
	var out []machine.Resource
	for _, key := range keys {
		out = append(out, keyResource(key))
	}
	return out, nil
}

func (d *Driver) List(ctx context.Context) ([]machine.Owned, error) {
	all := hcloud.ListOpts{LabelSelector: labelMachine}
	volumes, err := d.Client.Volume.AllWithOpts(ctx, hcloud.VolumeListOpts{ListOpts: all})
	if err != nil {
		return nil, fmt.Errorf("list volumes: %w", err)
	}
	servers, err := d.Client.Server.AllWithOpts(ctx, hcloud.ServerListOpts{ListOpts: all})
	if err != nil {
		return nil, fmt.Errorf("list servers: %w", err)
	}
	var out []machine.Owned
	for _, volume := range volumes {
		out = append(out, machine.Owned{
			MachineID: volume.Labels[labelMachine],
			ID:        volumePrefix + strconv.FormatInt(volume.ID, 10),
			State:     "volume",
			Created:   volume.Created,
		})
	}
	for _, server := range servers {
		out = append(out, machine.Owned{
			MachineID: server.Labels[labelMachine],
			ID:        serverPrefix + strconv.FormatInt(server.ID, 10),
			State:     string(server.Status),
			Created:   server.Created,
		})
	}
	return out, nil
}

func (d *Driver) Server(ctx context.Context) (*hcloud.Server, error) {
	_, server, err := d.lookup(ctx)
	return server, err
}
