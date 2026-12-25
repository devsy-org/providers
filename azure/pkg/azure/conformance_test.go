package azure

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/devsy-org/providers/lib/machine/machinetest"
)

type fakeMachine struct {
	parts  map[string]bool
	marks  map[string]string
	state  PowerState
	settle int
}

func (m *fakeMachine) tick() {
	if m.settle == 0 {
		return
	}
	m.settle--
	if m.settle > 0 {
		return
	}
	switch m.state {
	case PowerTransitional:
		m.state = PowerRunning
	case PowerStopping:
		m.state = PowerStopped
	case PowerRunning, PowerStopped:
	}
}

type fakeCloud struct {
	mu       sync.Mutex
	machines map[string]*fakeMachine
	failed   map[string]int
	lost     map[string]int
	hooks    map[string]func()
}

func newFakeCloud() *fakeCloud {
	return &fakeCloud{
		machines: map[string]*fakeMachine{},
		failed:   map[string]int{},
		lost:     map[string]int{},
		hooks:    map[string]func(){},
	}
}

func blockers() map[string][]string {
	return map[string][]string{
		PartDisk:           {PartMachine},
		PartInterface:      {PartMachine},
		PartSecurityGroup:  {PartInterface},
		PartPublicIP:       {PartInterface},
		PartSubnet:         {PartInterface},
		PartVirtualNetwork: {PartSubnet},
	}
}

func requirements() map[string][]string {
	return map[string][]string{
		PartSubnet:    {PartVirtualNetwork},
		PartInterface: {PartSubnet, PartPublicIP, PartSecurityGroup},
		PartMachine:   {PartInterface},
		PartRole:      {PartMachine},
	}
}

type fakeAPI struct {
	cloud *fakeCloud
	name  string
}

func (a fakeAPI) Mark(ctx context.Context, part string) (string, error) {
	c := a.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.step(ctx, "mark:"+part); err != nil {
		return "", err
	}
	if part == PartSubnet {
		part = PartVirtualNetwork
	}
	m := c.machines[a.name]
	if m == nil || !m.parts[part] {
		return "", nil
	}
	return m.marks[part], nil
}

func (a fakeAPI) Machine(ctx context.Context) (MachineInfo, bool, error) {
	c := a.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.step(ctx, "get:"+PartMachine); err != nil {
		return MachineInfo{}, false, err
	}
	m := c.machines[a.name]
	if m == nil || !m.parts[PartMachine] {
		return MachineInfo{}, false, nil
	}
	m.tick()
	return MachineInfo{State: m.state, Attempt: m.marks[PartMachine]}, true, nil
}

func (a fakeAPI) Machines(context.Context) ([]string, error) {
	c := a.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for name, m := range c.machines {
		if m.parts[PartMachine] {
			out = append(out, name)
		}
	}
	return out, nil
}

func (a fakeAPI) Exists(ctx context.Context, part string) (bool, error) {
	c := a.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.step(ctx, "get:"+part); err != nil {
		return false, err
	}
	m := c.machines[a.name]
	return m != nil && m.parts[part], nil
}

func (a fakeAPI) Create(ctx context.Context, part, attempt string) error {
	c := a.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.step(ctx, "create:"+part); err != nil {
		return err
	}
	m := c.machines[a.name]
	if m == nil {
		m = &fakeMachine{parts: map[string]bool{}, marks: map[string]string{}}
		c.machines[a.name] = m
	}
	if err := m.accepts(part); err != nil {
		return err
	}
	if part != PartVirtualNetwork || !m.parts[part] {
		m.marks[part] = attempt
	}
	m.parts[part] = true
	if part == PartMachine {
		m.parts[PartDisk] = true
		m.state, m.settle = PowerTransitional, 2
	}
	return c.after("create:" + part)
}

func (m *fakeMachine) accepts(part string) error {
	for _, needed := range requirements()[part] {
		if !m.parts[needed] {
			return fmt.Errorf("%s needs %s, which does not exist", part, needed)
		}
	}
	if part == PartMachine && m.parts[PartMachine] {
		return fmt.Errorf("%w: %s", machine.ErrExists, part)
	}
	return nil
}

func (a fakeAPI) Delete(ctx context.Context, part string) error {
	c := a.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.step(ctx, "delete:"+part); err != nil {
		return err
	}
	m := c.machines[a.name]
	if m == nil || !m.parts[part] {
		return nil
	}
	for _, blocker := range blockers()[part] {
		if m.parts[blocker] {
			return fmt.Errorf("%s is still used by %s", part, blocker)
		}
	}
	delete(m.parts, part)
	if part == PartMachine {
		delete(m.parts, PartRole)
	}
	return nil
}

func (a fakeAPI) Start(ctx context.Context) error {
	return a.power(ctx, "start", PowerTransitional)
}

func (a fakeAPI) Stop(ctx context.Context) error {
	return a.power(ctx, "stop", PowerStopping)
}

func (a fakeAPI) power(ctx context.Context, step string, state PowerState) error {
	c := a.cloud
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.step(ctx, step); err != nil {
		return err
	}
	m := c.machines[a.name]
	if m == nil || !m.parts[PartMachine] {
		return fmt.Errorf("virtual machine %s does not exist", a.name)
	}
	m.state, m.settle = state, 2
	return nil
}

func (c *fakeCloud) step(ctx context.Context, name string) error {
	if hook := c.hooks[name]; hook != nil {
		delete(c.hooks, name)
		c.mu.Unlock()
		hook()
		c.mu.Lock()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.failed[name] > 0 {
		c.failed[name]--
		return fmt.Errorf("%s: %w", name, machinetest.ErrInjected)
	}
	return nil
}

func (c *fakeCloud) after(name string) error {
	if c.lost[name] > 0 {
		c.lost[name]--
		return fmt.Errorf("%s: reply lost: %w", name, machinetest.ErrInjected)
	}
	return nil
}

func (c *fakeCloud) locked(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fn()
}

func (c *fakeCloud) billable() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for name, m := range c.machines {
		for part := range m.parts {
			if part != PartRole {
				out = append(out, name+"/"+part)
			}
		}
	}
	slices.Sort(out)
	return out
}

func prefixed(prefix string, parts ...string) []string {
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		out = append(out, prefix+part)
	}
	return out
}

func TestConformanceAgainstFakeCloud(t *testing.T) {
	cloud := newFakeCloud()
	backoff := machine.Backoff{Initial: time.Millisecond, Max: 2 * time.Millisecond}
	released := func(t *testing.T, machineID string) {
		t.Helper()
		api := fakeAPI{cloud: cloud, name: machineID}
		order := []string{
			PartVirtualNetwork, PartSubnet, PartPublicIP, PartSecurityGroup,
			PartInterface, PartMachine, PartRole,
		}
		for _, part := range order {
			if err := api.Create(t.Context(), part, ""); err != nil {
				t.Fatal(err)
			}
		}
		cloud.locked(
			func() { cloud.machines[machineID].state, cloud.machines[machineID].settle = PowerRunning, 0 },
		)
	}
	created := []string{
		PartVirtualNetwork, PartSubnet, PartPublicIP, PartSecurityGroup,
		PartInterface, PartMachine, PartRole,
	}
	deleted := []string{
		PartMachine, PartDisk, PartInterface, PartSecurityGroup,
		PartPublicIP, PartSubnet, PartVirtualNetwork,
	}
	machinetest.Conformance(t, machinetest.Harness{
		UniqueNames: true,
		Engine: func(_ *testing.T, machineID, folder string) *machine.Engine {
			return &machine.Engine{
				Driver:    &Driver{API: fakeAPI{cloud: cloud, name: machineID}, Name: machineID},
				MachineID: machineID,
				Folder:    folder,
				Backoff:   backoff,
			}
		},
		Billable: func(*testing.T) []string { return cloud.billable() },
		Legacy:   released,
		Faults: &machinetest.Faults{
			CreateSteps: prefixed("create:", created...),
			DeleteSteps: prefixed("delete:", deleted...),
			FindStep:    "get:" + PartMachine,
			Fail:        func(step string) { cloud.locked(func() { cloud.failed[step]++ }) },
			LoseReply:   func(step string) { cloud.locked(func() { cloud.lost[step]++ }) },
			Interrupt:   func(step string, cancel func()) { cloud.locked(func() { cloud.hooks[step] = cancel }) },
			Clear: func() {
				cloud.locked(func() {
					clear(cloud.failed)
					clear(cloud.lost)
					clear(cloud.hooks)
				})
			},
		},
		Timeout: 10 * time.Second,
	})
}
