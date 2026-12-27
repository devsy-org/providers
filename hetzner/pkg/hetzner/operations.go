package hetzner

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func serverState(status hcloud.ServerStatus) machine.State {
	switch status {
	case hcloud.ServerStatusRunning:
		return machine.StateRunning
	case hcloud.ServerStatusOff:
		return machine.StateStopped
	case hcloud.ServerStatusStopping:
		return machine.StateStopping
	case hcloud.ServerStatusDeleting:
		return machine.StateDeleting
	default:
		return machine.StateStarting
	}
}

func (d *Driver) powerOn(ctx context.Context, server *hcloud.Server) error {
	action, _, err := d.Client.Server.Poweron(ctx, server)
	if err == nil {
		err = d.wait(ctx, action)
	}
	if err != nil {
		return d.explain("power on server", err)
	}
	return d.Ready(ctx, address(server))
}

func (d *Driver) replaceServer(ctx context.Context, volume *hcloud.Volume) error {
	publicKey, err := d.PublicKey()
	if err != nil {
		return err
	}
	key, _, err := d.ensureKey(ctx, publicKey, d.labels(volume.Labels[labelAttempt]))
	if err != nil {
		return err
	}
	location := d.Location
	if volume.Location != nil {
		location = volume.Location.Name
	}
	return d.boot(ctx, bootSpec{
		volume:    volume,
		location:  location,
		key:       key,
		publicKey: publicKey,
	})
}

func sameAttempt(attempt string, volume *hcloud.Volume, server *hcloud.Server) error {
	if attempt == "" {
		return nil
	}
	if volume != nil && volume.Labels[labelAttempt] != attempt {
		return fmt.Errorf("volume %d: %w", volume.ID, machine.ErrNotMine)
	}
	if server != nil && server.Labels[labelAttempt] != attempt {
		return fmt.Errorf("server %d: %w", server.ID, machine.ErrNotMine)
	}
	return nil
}

func (d *Driver) lookup(ctx context.Context) (*hcloud.Volume, *hcloud.Server, error) {
	volumes, err := d.Client.Volume.AllWithOpts(
		ctx,
		hcloud.VolumeListOpts{ListOpts: d.selector()},
	)
	if err != nil {
		return nil, nil, d.explain("list volumes", err)
	}
	servers, err := d.Client.Server.AllWithOpts(
		ctx,
		hcloud.ServerListOpts{ListOpts: d.selector()},
	)
	if err != nil {
		return nil, nil, d.explain("list servers", err)
	}
	if len(volumes) > 1 || len(servers) > 1 {
		return nil, nil, fmt.Errorf(
			"%d volumes and %d servers are labelled %s=%s: %w",
			len(volumes), len(servers), labelMachine, d.Name, machine.ErrAmbiguous,
		)
	}
	var volume *hcloud.Volume
	var server *hcloud.Server
	if len(volumes) == 1 {
		volume = volumes[0]
	}
	if len(servers) == 1 {
		server = servers[0]
	}
	return volume, server, nil
}

func (d *Driver) selector() hcloud.ListOpts {
	return hcloud.ListOpts{LabelSelector: labelMachine + "=" + d.Name}
}

func (d *Driver) labels(attempt string) map[string]string {
	labels := map[string]string{labelMachine: d.Name}
	if attempt != "" {
		labels[labelAttempt] = attempt
	}
	return labels
}

func (d *Driver) ensureKey(
	ctx context.Context,
	publicKey string,
	labels map[string]string,
) (*hcloud.SSHKey, bool, error) {
	existing, _, err := d.Client.SSHKey.GetByName(ctx, d.Name)
	if err != nil {
		return nil, false, d.explain("look up ssh key", err)
	}
	if existing != nil {
		if sameKey(existing.PublicKey, publicKey) {
			return existing, false, nil
		}
		if existing.Labels[labelMachine] != d.Name {
			return nil, false, fmt.Errorf(
				"an ssh key named %s already exists and was not made by Devsy: %w",
				d.Name, machine.ErrExists,
			)
		}
		_, err := d.Client.SSHKey.Delete(ctx, existing)
		if ignoreNotFound(err) != nil {
			return nil, false, d.explain("replace ssh key", err)
		}
	}
	key, _, err := d.Client.SSHKey.Create(ctx, hcloud.SSHKeyCreateOpts{
		Name:      d.Name,
		PublicKey: strings.TrimSpace(publicKey),
		Labels:    labels,
	})
	if err != nil {
		return nil, false, d.explain("upload ssh key", err)
	}
	return key, true, nil
}

type bootSpec struct {
	volume    *hcloud.Volume
	location  string
	key       *hcloud.SSHKey
	publicKey string
}

func (d *Driver) boot(ctx context.Context, from bootSpec) error {
	var result hcloud.ServerCreateResult
	spec := machine.RetrySpec{Attempts: 5, Backoff: d.Backoff, Retryable: d.Retryable}
	err := machine.Retry(ctx, spec, func(ctx context.Context) error {
		var err error
		result, _, err = d.Client.Server.Create(ctx, hcloud.ServerCreateOpts{
			Name:       d.Name,
			ServerType: &hcloud.ServerType{Name: d.ServerType},
			Image:      &hcloud.Image{Name: d.Image},
			Location:   &hcloud.Location{Name: from.location},
			SSHKeys:    []*hcloud.SSHKey{from.key},
			Volumes:    []*hcloud.Volume{{ID: from.volume.ID}},
			Automount:  new(false),
			Labels:     d.labels(from.volume.Labels[labelAttempt]),
			UserData:   userData(from.publicKey, from.volume.ID),
		})
		return err
	})
	if err != nil {
		return d.explain("create server", err)
	}
	if err := d.wait(ctx, append(result.NextActions, result.Action)...); err != nil {
		return d.explain("create server", err)
	}
	return d.Ready(ctx, address(result.Server))
}

func (d *Driver) shutdown(ctx context.Context, server *hcloud.Server) {
	ctx, cancel := context.WithTimeout(ctx, d.ShutdownFor)
	defer cancel()
	if _, _, err := d.Client.Server.Shutdown(ctx, server); err != nil {
		return
	}
	spec := machine.WaitSpec{
		What:    "server to shut down",
		Timeout: d.ShutdownFor,
		Backoff: d.Backoff,
	}
	_ = machine.Wait(ctx, spec, func(ctx context.Context) (bool, error) {
		current, _, err := d.Client.Server.GetByID(ctx, server.ID)
		if err != nil {
			return false, err
		}
		return current == nil || current.Status == hcloud.ServerStatusOff, nil
	})
}

func (d *Driver) requestServerDeletion(
	ctx context.Context,
	server *hcloud.Server,
) ([]*hcloud.Action, error) {
	result, _, err := d.Client.Server.DeleteWithResult(ctx, server)
	if hcloud.IsError(err, hcloud.ErrorCodeNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, d.explain("delete server", err)
	}
	return []*hcloud.Action{result.Action}, nil
}

func (d *Driver) deleteServer(ctx context.Context, server *hcloud.Server) error {
	actions, err := d.requestServerDeletion(ctx, server)
	if err != nil {
		return err
	}
	if err := d.wait(ctx, actions...); err != nil {
		return d.explain("delete server", err)
	}
	return nil
}

func (d *Driver) deleteVolume(ctx context.Context, id int64) error {
	spec := machine.WaitSpec{
		What:    fmt.Sprintf("volume %d to detach", id),
		Timeout: 3 * time.Minute,
		Backoff: d.Backoff,
	}
	detaching := false
	err := machine.Wait(ctx, spec, func(ctx context.Context) (bool, error) {
		volume, _, err := d.Client.Volume.GetByID(ctx, id)
		if err != nil || volume == nil {
			return err == nil, err
		}
		if volume.Server == nil {
			return d.destroyVolume(ctx, volume)
		}
		if !detaching {
			detaching, err = d.detach(ctx, volume)
		}
		return false, err
	})
	if err != nil {
		return d.explain("delete volume", err)
	}
	return nil
}

func (d *Driver) detach(ctx context.Context, volume *hcloud.Volume) (bool, error) {
	_, _, err := d.Client.Volume.Detach(ctx, volume)
	if d.Retryable(err) {
		return false, nil
	}
	return err == nil, ignoreNotFound(err)
}

func (d *Driver) destroyVolume(ctx context.Context, volume *hcloud.Volume) (bool, error) {
	_, err := d.Client.Volume.Delete(ctx, volume)
	if d.Retryable(err) {
		return false, nil
	}
	return true, ignoreNotFound(err)
}

func (d *Driver) wait(ctx context.Context, actions ...*hcloud.Action) error {
	actions = slices.DeleteFunc(actions, func(a *hcloud.Action) bool { return a == nil })
	if len(actions) == 0 {
		return nil
	}
	return d.Client.Action.WaitFor(ctx, actions...)
}

func (d *Driver) explain(what string, err error) error {
	switch {
	case hcloud.IsError(err, hcloud.ErrorCodeUniquenessError):
		return fmt.Errorf("%s: %w: %w", what, machine.ErrExists, err)
	case hcloud.IsError(
		err,
		hcloud.ErrorCodeResourceUnavailable,
		hcloud.ErrorCodePlacementError,
	):
		return fmt.Errorf(
			"%s: no %s server is available here, try another MACHINE_TYPE or REGION: %w",
			what,
			d.ServerType,
			err,
		)
	case hcloud.IsError(err, hcloud.ErrorCodeUnauthorized):
		return fmt.Errorf("%s: Hetzner rejected the API token: %w", what, err)
	}
	return fmt.Errorf("%s: %w", what, err)
}

func keyResource(key *hcloud.SSHKey) machine.Resource {
	return machine.Resource{Kind: kindSSHKey, ID: strconv.FormatInt(key.ID, 10)}
}

func sameKey(a, b string) bool {
	left, right := strings.Fields(a), strings.Fields(b)
	return len(left) > 1 && len(right) > 1 && left[0] == right[0] && left[1] == right[1]
}

func address(server *hcloud.Server) string {
	if server == nil || server.PublicNet.IPv4.IP == nil {
		return ""
	}
	return server.PublicNet.IPv4.IP.String()
}

func ignoreNotFound(err error) error {
	if hcloud.IsError(err, hcloud.ErrorCodeNotFound) {
		return nil
	}
	return err
}

func isLocalAddress(address string) bool {
	wanted := net.ParseIP(address)
	local, err := net.InterfaceAddrs()
	if wanted == nil || err != nil {
		return false
	}
	return slices.ContainsFunc(local, func(addr net.Addr) bool {
		network, ok := addr.(*net.IPNet)
		return ok && network.IP.Equal(wanted)
	})
}
