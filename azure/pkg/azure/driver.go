package azure

import (
	"context"
	"fmt"

	"github.com/devsy-org/providers/lib/machine"
)

const (
	PartVirtualNetwork = "virtual-network"
	PartSubnet         = "subnet"
	PartPublicIP       = "public-ip"
	PartSecurityGroup  = "network-security-group"
	PartInterface      = "network-interface"
	PartDisk           = "disk"
	PartMachine        = "virtual-machine"
	PartRole           = "self-stop-role"
)

type PowerState string

const (
	PowerRunning      PowerState = "running"
	PowerStopped      PowerState = "stopped"
	PowerStopping     PowerState = "stopping"
	PowerTransitional PowerState = "transitional"
)

type MachineInfo struct {
	State   PowerState
	Attempt string
}

type API interface {
	Machine(ctx context.Context) (info MachineInfo, found bool, err error)
	Exists(ctx context.Context, part string) (bool, error)
	Mark(ctx context.Context, part string) (string, error)
	Create(ctx context.Context, part, attempt string) error
	Delete(ctx context.Context, part string) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Machines(ctx context.Context) ([]string, error)
}

type Driver struct {
	API  API
	Name string
}

var (
	_ machine.Driver          = (*Driver)(nil)
	_ machine.ResourceDeleter = (*Driver)(nil)
	_ machine.StrayFinder     = (*Driver)(nil)
	_ machine.Lister          = (*Driver)(nil)
	_ machine.Marker          = (*Driver)(nil)
)

func (d *Driver) MarksAttempts() {}

func supportingParts() []string {
	return []string{
		PartVirtualNetwork,
		PartSubnet,
		PartPublicIP,
		PartSecurityGroup,
		PartInterface,
		PartDisk,
	}
}

func (d *Driver) Find(ctx context.Context) ([]machine.Instance, error) {
	info, found, err := d.API.Machine(ctx)
	if err != nil {
		return nil, fmt.Errorf("get virtual machine: %w", err)
	}
	if !found {
		return nil, nil
	}
	states := map[PowerState]machine.State{
		PowerRunning:  machine.StateRunning,
		PowerStopped:  machine.StateStopped,
		PowerStopping: machine.StateStopping,
	}
	instance := machine.Instance{ID: d.Name, State: machine.StateStarting, Attempt: info.Attempt}
	if known, ok := states[info.State]; ok {
		instance.State = known
	}
	return []machine.Instance{instance}, nil
}

func (d *Driver) Create(ctx context.Context, tx *machine.Tx) error {
	for _, part := range supportingParts() {
		if err := tx.Record(d.resource(part)); err != nil {
			return err
		}
		if part == PartDisk {
			continue
		}
		if err := d.API.Create(ctx, part, tx.Attempt()); err != nil {
			return fmt.Errorf("create %s: %w", part, err)
		}
	}
	if err := tx.Record(machine.Resource{Kind: machine.KindInstance, ID: d.Name}); err != nil {
		return err
	}
	if err := d.API.Create(ctx, PartMachine, tx.Attempt()); err != nil {
		return fmt.Errorf("create %s: %w", PartMachine, err)
	}
	if err := d.API.Create(ctx, PartRole, tx.Attempt()); err != nil {
		return fmt.Errorf("assign self-stop role to VM identity: %w", err)
	}
	return nil
}

func (d *Driver) Start(ctx context.Context, _ machine.Instance) error {
	return d.API.Start(ctx)
}

func (d *Driver) Stop(ctx context.Context, _ machine.Instance) error {
	return d.API.Stop(ctx)
}

func (d *Driver) Delete(ctx context.Context, instance machine.Instance) error {
	if instance.ID != d.Name {
		return fmt.Errorf(
			"virtual machine %s is not machine %s, refusing to delete it",
			instance.ID,
			d.Name,
		)
	}
	if instance.Attempt != "" {
		info, found, err := d.API.Machine(ctx)
		if err != nil || !found {
			return err
		}
		if info.Attempt != instance.Attempt {
			return fmt.Errorf("virtual machine %s: %w", d.Name, machine.ErrNotMine)
		}
	}
	return d.API.Delete(ctx, PartMachine)
}

func (d *Driver) DeleteResource(ctx context.Context, resource machine.Resource) error {
	if resource.ID != d.Name {
		return fmt.Errorf("%s %s is not part of machine %s", resource.Kind, resource.ID, d.Name)
	}
	if resource.Attempt != "" {
		if err := d.confirm(ctx, resource); err != nil {
			return err
		}
	}
	for _, part := range holders(resource.Kind) {
		if err := d.API.Delete(ctx, part); err != nil {
			return fmt.Errorf("delete %s: %w", part, err)
		}
	}
	return d.API.Delete(ctx, resource.Kind)
}

func holders(part string) []string {
	switch part {
	case PartSecurityGroup, PartPublicIP, PartSubnet:
		return []string{PartInterface}
	case PartVirtualNetwork:
		return []string{PartInterface, PartSubnet}
	}
	return nil
}

func (d *Driver) Strays(ctx context.Context) ([]machine.Resource, error) {
	var out []machine.Resource
	for _, part := range supportingParts() {
		exists, err := d.API.Exists(ctx, part)
		if err != nil {
			return nil, fmt.Errorf("look up %s: %w", part, err)
		}
		if exists {
			out = append(out, d.resource(part))
		}
	}
	return out, nil
}

func (d *Driver) List(ctx context.Context) ([]machine.Owned, error) {
	names, err := d.API.Machines(ctx)
	if err != nil {
		return nil, err
	}
	var out []machine.Owned
	for _, name := range names {
		out = append(out, machine.Owned{MachineID: name, ID: name})
	}
	return out, nil
}

func (d *Driver) confirm(ctx context.Context, resource machine.Resource) error {
	info, found, err := d.API.Machine(ctx)
	if err != nil {
		return err
	}
	if found && info.Attempt != resource.Attempt {
		return fmt.Errorf("%s of %s: %w", resource.Kind, d.Name, machine.ErrNotMine)
	}
	for _, part := range append(holders(resource.Kind), resource.Kind) {
		mark, err := d.API.Mark(ctx, part)
		if err != nil {
			return fmt.Errorf("read the mark on %s: %w", part, err)
		}
		if mark != "" && mark != resource.Attempt {
			return fmt.Errorf("%s of %s: %w", part, d.Name, machine.ErrNotMine)
		}
	}
	return nil
}

func (d *Driver) resource(part string) machine.Resource {
	return machine.Resource{Kind: part, ID: d.Name}
}
