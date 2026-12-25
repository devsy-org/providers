package aws

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/smithy-go"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/lib/machine"
)

const (
	kindVolume    = "volume"
	tagKeyAttempt = "devsy-attempt"
)

type Driver struct {
	Provider *AwsProvider
}

var (
	_ machine.Driver          = (*Driver)(nil)
	_ machine.ResourceDeleter = (*Driver)(nil)
	_ machine.Lister          = (*Driver)(nil)
	_ machine.StrayFinder     = (*Driver)(nil)
	_ machine.Marker          = (*Driver)(nil)
)

func (d *Driver) MarksAttempts() {}

func attemptOf(tags []types.Tag) string {
	for _, tag := range tags {
		if aws.ToString(tag.Key) == tagKeyAttempt {
			return aws.ToString(tag.Value)
		}
	}
	return ""
}

func attemptTags(attempt string) []types.Tag {
	if attempt == "" {
		return nil
	}
	return []types.Tag{{Key: aws.String(tagKeyAttempt), Value: aws.String(attempt)}}
}

func NewEngine(provider *AwsProvider) *machine.Engine {
	return &machine.Engine{
		Driver:    &Driver{Provider: provider},
		MachineID: provider.Config.MachineID,
		Folder:    provider.Config.MachineFolder,
		Logf:      log.Debugf,
		Warnf:     log.Warnf,
	}
}

func instanceState(name types.InstanceStateName) (machine.State, bool) {
	switch name {
	case types.InstanceStateNameRunning:
		return machine.StateRunning, true
	case types.InstanceStateNameStopped:
		return machine.StateStopped, true
	case types.InstanceStateNamePending:
		return machine.StateStarting, true
	case types.InstanceStateNameStopping:
		return machine.StateStopping, true
	case types.InstanceStateNameShuttingDown:
		return machine.StateDeleting, true
	case types.InstanceStateNameTerminated:
		return 0, false
	}
	return 0, false
}

func describeInstances(
	ctx context.Context,
	cfg aws.Config,
	filters []types.Filter,
) ([]types.Instance, error) {
	svc := ec2.NewFromConfig(cfg)
	filters = append(filters, types.Filter{
		Name:   aws.String("instance-state-name"),
		Values: anyState(),
	})
	paginator := ec2.NewDescribeInstancesPaginator(
		svc,
		&ec2.DescribeInstancesInput{Filters: filters},
	)
	var out []types.Instance
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, reservation := range page.Reservations {
			out = append(out, reservation.Instances...)
		}
	}
	return out, nil
}

func (d *Driver) Find(ctx context.Context) ([]machine.Instance, error) {
	instances, err := describeInstances(ctx, d.Provider.AwsConfig, []types.Filter{{
		Name:   aws.String("tag:" + tagKeyDevsy),
		Values: []string{d.Provider.Config.MachineID},
	}})
	if err != nil {
		return nil, err
	}
	out := make([]machine.Instance, 0, len(instances))
	for _, inst := range instances {
		if inst.State == nil {
			continue
		}
		state, ok := instanceState(inst.State.Name)
		if !ok {
			continue
		}
		out = append(out, machine.Instance{
			ID:      aws.ToString(inst.InstanceId),
			State:   state,
			Created: aws.ToTime(inst.LaunchTime),
			Attempt: attemptOf(inst.Tags),
		})
	}
	return out, nil
}

func (d *Driver) Create(ctx context.Context, tx *machine.Tx) error {
	return create(ctx, d.Provider, tx)
}

func (d *Driver) Start(ctx context.Context, instance machine.Instance) error {
	return Start(ctx, d.Provider, instance.ID)
}

func (d *Driver) Stop(ctx context.Context, instance machine.Instance) error {
	return Stop(ctx, d.Provider, instance.ID)
}

func (d *Driver) Delete(ctx context.Context, instance machine.Instance) error {
	inst, ok, err := d.owned(ctx, instance.ID)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if instance.Attempt != "" && attemptOf(inst.Tags) != instance.Attempt {
		return fmt.Errorf("instance %s: %w", instance.ID, machine.ErrNotMine)
	}
	target := NewMachineFromInstance(inst)
	if instance.Attempt != "" {
		if target.SharedName, err = d.nameShared(ctx, instance.ID); err != nil {
			return err
		}
	}
	return Delete(ctx, d.Provider, target)
}

func (d *Driver) DeleteResource(ctx context.Context, resource machine.Resource) error {
	if resource.Kind != kindVolume {
		return fmt.Errorf("unknown resource kind %q", resource.Kind)
	}
	if resource.Attempt != "" {
		if err := d.confirmVolume(ctx, resource); err != nil {
			return err
		}
	}
	return deleteVolume(ctx, d.Provider.AwsConfig, resource.ID)
}

func (d *Driver) Strays(ctx context.Context) ([]machine.Resource, error) {
	svc := ec2.NewFromConfig(d.Provider.AwsConfig)
	pages := ec2.NewDescribeVolumesPaginator(svc, &ec2.DescribeVolumesInput{
		Filters: []types.Filter{
			{
				Name:   aws.String("tag:Name"),
				Values: []string{dataVolumeName(d.Provider.Config.MachineID)},
			},
			{Name: aws.String("status"), Values: []string{string(types.VolumeStateAvailable)}},
		},
	})
	var out []machine.Resource
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if apiErrorCode(err) == "UnauthorizedOperation" && !d.Provider.Config.HasDataVolume() {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		for _, volume := range page.Volumes {
			out = append(out, machine.Resource{Kind: kindVolume, ID: aws.ToString(volume.VolumeId)})
		}
	}
	return out, nil
}

func (d *Driver) List(ctx context.Context) ([]machine.Owned, error) {
	instances, err := describeInstances(ctx, d.Provider.AwsConfig, []types.Filter{{
		Name:   aws.String("tag-key"),
		Values: []string{tagKeyDevsy},
	}})
	if err != nil {
		return nil, err
	}
	var out []machine.Owned
	for _, inst := range instances {
		owned := machine.Owned{
			ID:      aws.ToString(inst.InstanceId),
			Created: aws.ToTime(inst.LaunchTime),
		}
		if inst.State != nil {
			owned.State = string(inst.State.Name)
		}
		for _, tag := range inst.Tags {
			if aws.ToString(tag.Key) == tagKeyDevsy {
				owned.MachineID = aws.ToString(tag.Value)
			}
		}
		out = append(out, owned)
	}
	return out, nil
}

func (d *Driver) nameShared(ctx context.Context, instanceID string) (bool, error) {
	found, err := d.Find(ctx)
	if err != nil {
		return false, err
	}
	for _, other := range found {
		if other.ID != instanceID && other.State != machine.StateDeleting {
			return true, nil
		}
	}
	return false, nil
}

func (d *Driver) confirmVolume(ctx context.Context, resource machine.Resource) error {
	svc := ec2.NewFromConfig(d.Provider.AwsConfig)
	out, err := svc.DescribeVolumes(ctx, &ec2.DescribeVolumesInput{
		VolumeIds: []string{resource.ID},
	})
	if apiErrorCode(err) == "InvalidVolume.NotFound" {
		return nil
	}
	if err != nil {
		return err
	}
	for _, volume := range out.Volumes {
		if attemptOf(volume.Tags) != resource.Attempt {
			return fmt.Errorf("volume %s: %w", resource.ID, machine.ErrNotMine)
		}
	}
	return nil
}

func (d *Driver) owned(ctx context.Context, instanceID string) (types.Instance, bool, error) {
	svc := ec2.NewFromConfig(d.Provider.AwsConfig)
	out, err := svc.DescribeInstances(ctx, &ec2.DescribeInstancesInput{
		InstanceIds: []string{instanceID},
	})
	if apiErrorCode(err) == "InvalidInstanceID.NotFound" {
		return types.Instance{}, false, nil
	}
	if err != nil {
		return types.Instance{}, false, err
	}
	if len(out.Reservations) == 0 || len(out.Reservations[0].Instances) == 0 {
		return types.Instance{}, false, nil
	}
	inst := out.Reservations[0].Instances[0]
	if inst.State == nil || inst.State.Name == types.InstanceStateNameTerminated {
		return types.Instance{}, false, nil
	}
	if !d.tagged(inst) {
		return types.Instance{}, false, fmt.Errorf(
			"instance %s is not tagged %s=%s, refusing to delete it",
			instanceID, tagKeyDevsy, d.Provider.Config.MachineID,
		)
	}
	return inst, true, nil
}

func (d *Driver) tagged(inst types.Instance) bool {
	for _, tag := range inst.Tags {
		if aws.ToString(tag.Key) == tagKeyDevsy &&
			aws.ToString(tag.Value) == d.Provider.Config.MachineID {
			return true
		}
	}
	return false
}

var errNoRunningInstance = errors.New("no running instance found")

func StopMachine(ctx context.Context, provider *AwsProvider) error {
	engine := NewEngine(provider)
	engine.NoWait = os.Getenv("MACHINE_FOLDER") == ""
	err := engine.Stop(ctx)
	if errors.Is(err, machine.ErrNotFound) {
		return errNoRunningInstance
	}
	return err
}

func MachineStatus(ctx context.Context, provider *AwsProvider) (machine.Status, error) {
	started := time.Now()
	status, err := NewEngine(provider).Status(ctx)
	log.Debugf(
		"machine %s status is %s (%s)",
		provider.Config.MachineID,
		status,
		time.Since(started),
	)
	return status, err
}

func apiErrorCode(err error) string {
	if apiErr, ok := errors.AsType[smithy.APIError](err); ok {
		return apiErr.ErrorCode()
	}
	return ""
}

func dataVolumeName(machineID string) string {
	return "devsy-data-" + machineID
}
