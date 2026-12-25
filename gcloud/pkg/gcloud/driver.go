package gcloud

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/compute/apiv1/computepb"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/lib/machine"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/iterator"
)

const (
	machinePrefix   = "devsy-"
	statusSuspended = "SUSPENDED"
	labelAttempt    = "devsy-attempt"
)

type Driver struct {
	Client *Client
	Name   string
	Build  func() (*computepb.Instance, error)
}

var (
	_ machine.Driver = (*Driver)(nil)
	_ machine.Lister = (*Driver)(nil)
	_ machine.Marker = (*Driver)(nil)
)

func (d *Driver) MarksAttempts() {}

func NewEngine(driver *Driver, folder string) *machine.Engine {
	return &machine.Engine{
		Driver:    driver,
		MachineID: driver.Name,
		Folder:    folder,
		Logf:      log.Debugf,
		Warnf:     log.Warnf,
	}
}

func instanceState(status string) machine.State {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "RUNNING":
		return machine.StateRunning
	case "TERMINATED", statusSuspended:
		return machine.StateStopped
	case "STOPPING", "SUSPENDING", "DEPROVISIONING":
		return machine.StateStopping
	}
	return machine.StateStarting
}

func instanceID(instance *computepb.Instance) string {
	if id := instance.GetId(); id != 0 {
		return strconv.FormatUint(id, 10)
	}
	return instance.GetName()
}

func (d *Driver) Find(ctx context.Context) ([]machine.Instance, error) {
	instance, err := d.Client.Get(ctx, d.Name)
	if err != nil || instance == nil {
		return nil, err
	}
	created, err := time.Parse(time.RFC3339, instance.GetCreationTimestamp())
	if err != nil {
		created = time.Time{}
	}
	return []machine.Instance{{
		ID:      instanceID(instance),
		State:   instanceState(instance.GetStatus()),
		Created: created,
		Attempt: instance.GetLabels()[labelAttempt],
	}}, nil
}

func (d *Driver) Create(ctx context.Context, tx *machine.Tx) error {
	instance, err := d.Build()
	if err != nil {
		return err
	}
	if attempt := tx.Attempt(); attempt != "" {
		if instance.Labels == nil {
			instance.Labels = map[string]string{}
		}
		instance.Labels[labelAttempt] = attempt
	}
	operation, err := d.Client.Insert(ctx, instance)
	if isConflict(err) {
		return fmt.Errorf("%w: %w", machine.ErrExists, err)
	}
	if err != nil {
		return err
	}
	if id := operation.Proto().GetTargetId(); id != 0 {
		resource := machine.Resource{
			Kind: machine.KindInstance,
			ID:   strconv.FormatUint(id, 10),
		}
		if err := tx.Record(resource); err != nil {
			return err
		}
	}
	return operation.Wait(ctx)
}

func (d *Driver) Start(ctx context.Context, _ machine.Instance) error {
	found, err := d.Client.Get(ctx, d.Name)
	if err != nil {
		return err
	}
	if found.GetStatus() == statusSuspended {
		return d.Client.Resume(ctx, d.Name)
	}
	return d.Client.Start(ctx, d.Name)
}

func (d *Driver) Stop(ctx context.Context, _ machine.Instance) error {
	return d.Client.Stop(ctx, d.Name, true)
}

func (d *Driver) Delete(ctx context.Context, instance machine.Instance) error {
	found, err := d.Client.Get(ctx, d.Name)
	if err != nil {
		return err
	}
	if found == nil || instanceID(found) != instance.ID {
		return nil
	}
	if instance.Attempt != "" && found.GetLabels()[labelAttempt] != instance.Attempt {
		return fmt.Errorf("instance %s: %w", instance.ID, machine.ErrNotMine)
	}
	err = d.Client.Delete(ctx, d.Name)
	if isNotFound(err) {
		return nil
	}
	return err
}

func (d *Driver) List(ctx context.Context) ([]machine.Owned, error) {
	it := d.Client.InstanceClient.List(ctx, &computepb.ListInstancesRequest{
		Project: d.Client.Project,
		Zone:    d.Client.Zone,
	})
	var out []machine.Owned
	for {
		instance, err := it.Next()
		if errors.Is(err, iterator.Done) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("list instances: %w", err)
		}
		if !strings.HasPrefix(instance.GetName(), machinePrefix) {
			continue
		}
		created, err := time.Parse(time.RFC3339, instance.GetCreationTimestamp())
		if err != nil {
			created = time.Time{}
		}
		out = append(out, machine.Owned{
			MachineID: instance.GetName(),
			ID:        instanceID(instance),
			State:     instance.GetStatus(),
			Created:   created,
		})
	}
}

func isNotFound(err error) bool {
	return hasCode(err, http.StatusNotFound)
}

func isConflict(err error) bool {
	return hasCode(err, http.StatusConflict)
}

func hasCode(err error, code int) bool {
	googleErr, ok := errors.AsType[*googleapi.Error](err)
	return ok && googleErr.Code == code
}
