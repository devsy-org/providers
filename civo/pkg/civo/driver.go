package civo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/civo/civogo"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/lib/machine"
)

const (
	machinePrefix = "devsy-"
	attemptPrefix = "devsy-attempt-"
)

type Driver struct {
	Provider *CivoProvider
}

var (
	_ machine.Driver = (*Driver)(nil)
	_ machine.Lister = (*Driver)(nil)
	_ machine.Marker = (*Driver)(nil)
)

func (d *Driver) MarksAttempts() {}

func attemptOf(tags []string) string {
	for _, tag := range tags {
		if attempt, ok := strings.CutPrefix(tag, attemptPrefix); ok {
			return attempt
		}
	}
	return ""
}

func NewEngine(provider *CivoProvider) *machine.Engine {
	return &machine.Engine{
		Driver:    &Driver{Provider: provider},
		MachineID: provider.Config.MachineID,
		Folder:    provider.Config.MachineFolder,
		Logf:      log.Debugf,
	}
}

func instanceState(status string) machine.State {
	switch strings.ToUpper(status) {
	case "ACTIVE":
		return machine.StateRunning
	case "SHUTOFF":
		return machine.StateStopped
	case "DELETING":
		return machine.StateDeleting
	}
	return machine.StateStarting
}

func (d *Driver) Find(context.Context) ([]machine.Instance, error) {
	instances, err := d.instances()
	if err != nil {
		return nil, err
	}
	out := make([]machine.Instance, 0, len(instances))
	for _, inst := range instances {
		out = append(out, machine.Instance{
			ID:      inst.ID,
			State:   instanceState(inst.Status),
			Created: inst.CreatedAt,
			Attempt: attemptOf(inst.Tags),
		})
	}
	return out, nil
}

func (d *Driver) Create(ctx context.Context, tx *machine.Tx) error {
	config, err := d.Provider.Client.NewInstanceConfig()
	if err != nil {
		return err
	}
	config.PublicIPRequired = "true"
	config.Count = 1
	config.Hostname = d.Provider.Config.MachineID
	config.Size = d.Provider.Config.MachineType
	config.Region = d.Provider.Config.Region
	if attempt := tx.Attempt(); attempt != "" {
		config.Tags = []string{attemptPrefix + attempt}
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	instance, err := d.Provider.Client.CreateInstance(config)
	if err != nil {
		return err
	}
	if err := tx.Record(machine.Resource{Kind: machine.KindInstance, ID: instance.ID}); err != nil {
		return err
	}
	return ctx.Err()
}

func (d *Driver) Start(_ context.Context, instance machine.Instance) error {
	_, err := d.Provider.Client.StartInstance(instance.ID)
	return err
}

func (d *Driver) Stop(_ context.Context, instance machine.Instance) error {
	_, err := d.Provider.Client.StopInstance(instance.ID)
	return err
}

func (d *Driver) Delete(_ context.Context, instance machine.Instance) error {
	owned, err := d.instances()
	if err != nil {
		return err
	}
	for _, inst := range owned {
		if inst.ID != instance.ID {
			continue
		}
		if instance.Attempt != "" && attemptOf(inst.Tags) != instance.Attempt {
			return fmt.Errorf("instance %s: %w", inst.ID, machine.ErrNotMine)
		}
		_, err := d.Provider.Client.DeleteInstance(inst.ID)
		if isNotFound(err) {
			return nil
		}
		return err
	}
	return nil
}

func (d *Driver) List(context.Context) ([]machine.Owned, error) {
	all, err := d.Provider.Client.ListAllInstances()
	if err != nil {
		return nil, err
	}
	var out []machine.Owned
	for _, inst := range all {
		if !strings.HasPrefix(inst.Hostname, machinePrefix) {
			continue
		}
		out = append(out, machine.Owned{
			MachineID: inst.Hostname,
			ID:        inst.ID,
			State:     inst.Status,
			Created:   inst.CreatedAt,
		})
	}
	return out, nil
}

func (d *Driver) instances() ([]civogo.Instance, error) {
	all, err := d.Provider.Client.ListAllInstances()
	if err != nil {
		return nil, err
	}
	var out []civogo.Instance
	for _, inst := range all {
		if inst.Hostname == d.Provider.Config.MachineID {
			out = append(out, inst)
		}
	}
	return out, nil
}

func isNotFound(err error) bool {
	if httpErr, ok := errors.AsType[civogo.HTTPError](err); ok {
		return httpErr.Code == http.StatusNotFound
	}
	return errors.Is(err, civogo.DatabaseInstanceNotFoundError)
}
