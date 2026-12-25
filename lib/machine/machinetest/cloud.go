package machinetest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/devsy-org/providers/lib/machine"
)

const (
	StepFind           = "find"
	StepCreateVolume   = "create-volume"
	StepRunInstance    = "run-instance"
	StepAttachVolume   = "attach-volume"
	StepStart          = "start"
	StepStop           = "stop"
	StepDeleteInstance = "delete-instance"
	StepDeleteVolume   = "delete-volume"

	KindVolume = "volume"
)

var ErrInjected = errors.New("injected failure")

type cloudInstance struct {
	id      string
	machine string
	state   machine.State
	settle  int
	created time.Time
	volume  string
	attempt string
}

type cloudVolume struct {
	machine  string
	instance string
	attempt  string
}

type Cloud struct {
	mu        sync.Mutex
	seq       int
	instances []*cloudInstance
	volumes   map[string]*cloudVolume
	lost      map[string]int
	faults    map[string]int
	hooks     map[string]func()
	Settle    int
}

func NewCloud() *Cloud {
	return &Cloud{
		volumes: map[string]*cloudVolume{},
		lost:    map[string]int{},
		faults:  map[string]int{},
		hooks:   map[string]func(){},
		Settle:  2,
	}
}

func (c *Cloud) Fail(step string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.faults[step]++
}

func (c *Cloud) FailTimes(step string, times int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.faults[step] = times
}

func (c *Cloud) LoseResponse(step string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lost[step]++
}

func (c *Cloud) OnStep(step string, hook func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hooks[step] = hook
}

func (c *Cloud) Billable() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for _, inst := range c.instances {
		if inst.state != machine.StateDeleting {
			out = append(out, inst.id)
		}
	}
	for id := range c.volumes {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func (c *Cloud) AddInstance(machineID string, state machine.State) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	inst := &cloudInstance{
		id:      c.nextID("i"),
		machine: machineID,
		state:   state,
		created: time.Unix(int64(c.seq), 0),
	}
	c.instances = append(c.instances, inst)
	return inst.id
}

func (c *Cloud) AddVolume(machineID string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.nextID("v")
	c.volumes[id] = &cloudVolume{machine: machineID}
	return id
}

func (c *Cloud) ClearFaults() {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.faults)
	clear(c.hooks)
	clear(c.lost)
}

func (c *Cloud) Driver(machineID string) *CloudDriver {
	return &CloudDriver{cloud: c, machineID: machineID}
}

func (c *Cloud) step(name string) error {
	if hook := c.hooks[name]; hook != nil {
		delete(c.hooks, name)
		c.mu.Unlock()
		hook()
		c.mu.Lock()
	}
	if c.faults[name] > 0 {
		c.faults[name]--
		return fmt.Errorf("%s: %w", name, ErrInjected)
	}
	return nil
}

func (c *Cloud) after(name string) error {
	if c.lost[name] > 0 {
		c.lost[name]--
		return fmt.Errorf("%s: response lost: %w", name, ErrInjected)
	}
	return nil
}

func (c *Cloud) nextID(prefix string) string {
	c.seq++
	return fmt.Sprintf("%s-%04d", prefix, c.seq)
}

type CloudDriver struct {
	cloud     *Cloud
	machineID string
}

var (
	_ machine.Driver          = (*CloudDriver)(nil)
	_ machine.ResourceDeleter = (*CloudDriver)(nil)
	_ machine.Lister          = (*CloudDriver)(nil)
	_ machine.StrayFinder     = (*CloudDriver)(nil)
	_ machine.RetryClassifier = (*CloudDriver)(nil)
	_ machine.Marker          = (*CloudDriver)(nil)
)

func (d *CloudDriver) MarksAttempts() {}

func (d *CloudDriver) Retryable(error) bool { return false }

func (d *CloudDriver) Find(context.Context) ([]machine.Instance, error) {
	c := d.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.step(StepFind); err != nil {
		return nil, err
	}
	var out []machine.Instance
	kept := c.instances[:0]
	for _, inst := range c.instances {
		if inst.tick() {
			continue
		}
		kept = append(kept, inst)
		if inst.machine == d.machineID {
			out = append(
				out,
				machine.Instance{
					ID:      inst.id,
					State:   inst.state,
					Created: inst.created,
					Attempt: inst.attempt,
				},
			)
		}
	}
	c.instances = kept
	return out, nil
}

func (d *CloudDriver) Create(ctx context.Context, tx *machine.Tx) error {
	c := d.cloud
	c.mu.Lock()
	defer c.mu.Unlock()

	volume, err := d.createVolume(ctx, tx)
	if err != nil {
		return err
	}
	inst, err := d.runInstance(ctx, tx)
	if err != nil {
		return err
	}
	if err := c.step(StepAttachVolume); err != nil {
		return err
	}
	inst.volume = volume
	c.volumes[volume].instance = inst.id
	return errors.Join(c.after(StepAttachVolume), ctx.Err())
}

func (d *CloudDriver) Start(_ context.Context, instance machine.Instance) error {
	c := d.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.step(StepStart); err != nil {
		return err
	}
	inst := d.get(instance.ID)
	if inst == nil {
		return fmt.Errorf("instance %s does not exist", instance.ID)
	}
	if inst.state != machine.StateStopped {
		return fmt.Errorf("instance %s is %s, cannot start", inst.id, inst.state)
	}
	inst.state, inst.settle = machine.StateStarting, c.Settle
	return nil
}

func (d *CloudDriver) Stop(_ context.Context, instance machine.Instance) error {
	c := d.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.step(StepStop); err != nil {
		return err
	}
	inst := d.get(instance.ID)
	if inst == nil {
		return fmt.Errorf("instance %s does not exist", instance.ID)
	}
	inst.state, inst.settle = machine.StateStopping, c.Settle
	return nil
}

func (d *CloudDriver) Delete(_ context.Context, instance machine.Instance) error {
	c := d.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.step(StepDeleteInstance); err != nil {
		return err
	}
	inst := d.get(instance.ID)
	if inst == nil || inst.state == machine.StateDeleting {
		return nil
	}
	if inst.machine != d.machineID {
		return fmt.Errorf("instance %s belongs to %s, not %s", inst.id, inst.machine, d.machineID)
	}
	if instance.Attempt != "" && inst.attempt != instance.Attempt {
		return fmt.Errorf("instance %s: %w", inst.id, machine.ErrNotMine)
	}
	inst.state, inst.settle = machine.StateDeleting, c.Settle
	if inst.volume != "" {
		delete(c.volumes, inst.volume)
	}
	return nil
}

func (d *CloudDriver) DeleteResource(_ context.Context, resource machine.Resource) error {
	c := d.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if resource.Kind != KindVolume {
		return fmt.Errorf("unknown resource kind %s", resource.Kind)
	}
	if err := c.step(StepDeleteVolume); err != nil {
		return err
	}
	volume := c.volumes[resource.ID]
	if volume != nil && resource.Attempt != "" && volume.attempt != resource.Attempt {
		return fmt.Errorf("volume %s: %w", resource.ID, machine.ErrNotMine)
	}
	delete(c.volumes, resource.ID)
	return nil
}

func (d *CloudDriver) Strays(context.Context) ([]machine.Resource, error) {
	c := d.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []machine.Resource
	for id, volume := range c.volumes {
		if volume.machine == d.machineID && volume.instance == "" {
			out = append(out, machine.Resource{Kind: KindVolume, ID: id})
		}
	}
	return out, nil
}

func (d *CloudDriver) List(context.Context) ([]machine.Owned, error) {
	c := d.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []machine.Owned
	for _, inst := range c.instances {
		if inst.state == machine.StateDeleting {
			continue
		}
		out = append(out, machine.Owned{
			MachineID: inst.machine,
			ID:        inst.id,
			State:     inst.state.String(),
			Created:   inst.created,
		})
	}
	return out, nil
}

func (d *CloudDriver) get(id string) *cloudInstance {
	for _, inst := range d.cloud.instances {
		if inst.id == id {
			return inst
		}
	}
	return nil
}

func (i *cloudInstance) tick() (gone bool) {
	if i.settle == 0 {
		return false
	}
	i.settle--
	if i.settle > 0 {
		return false
	}
	switch i.state {
	case machine.StateStarting:
		i.state = machine.StateRunning
	case machine.StateStopping:
		i.state = machine.StateStopped
	case machine.StateDeleting:
		return true
	case machine.StateRunning, machine.StateStopped:
	}
	return false
}

func (d *CloudDriver) createVolume(ctx context.Context, tx *machine.Tx) (string, error) {
	c := d.cloud
	if err := c.step(StepCreateVolume); err != nil {
		return "", err
	}
	volume := c.nextID("vol")
	c.volumes[volume] = &cloudVolume{machine: d.machineID, attempt: tx.Attempt()}
	if err := c.after(StepCreateVolume); err != nil {
		return "", err
	}
	if err := tx.Record(machine.Resource{Kind: KindVolume, ID: volume}); err != nil {
		return "", err
	}
	return volume, ctx.Err()
}

func (d *CloudDriver) runInstance(ctx context.Context, tx *machine.Tx) (*cloudInstance, error) {
	c := d.cloud
	if err := c.step(StepRunInstance); err != nil {
		return nil, err
	}
	inst := &cloudInstance{
		id:      c.nextID("i"),
		machine: d.machineID,
		state:   machine.StateStarting,
		settle:  c.Settle,
		created: time.Unix(int64(c.seq), 0),
		attempt: tx.Attempt(),
	}
	c.instances = append(c.instances, inst)
	if err := c.after(StepRunInstance); err != nil {
		return nil, err
	}
	if err := tx.Record(machine.Resource{Kind: machine.KindInstance, ID: inst.id}); err != nil {
		return nil, err
	}
	return inst, ctx.Err()
}
