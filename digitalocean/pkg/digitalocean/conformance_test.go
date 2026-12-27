package digitalocean

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/devsy-org/providers/lib/machine/machinetest"
	"github.com/digitalocean/godo"
)

type missingError struct{ what string }

func (e missingError) Error() string { return e.what + " not found" }

func (e missingError) NotFound() bool { return true }

type fakeDroplet struct {
	godo.Droplet
	settle int
}

type fakeAPI struct {
	mu       sync.Mutex
	seq      int
	droplets []*fakeDroplet
	volumes  []*godo.Volume
	failed   map[string]int
	lost     map[string]int
	hooks    map[string]func()
}

func newFakeAPI() *fakeAPI {
	return &fakeAPI{failed: map[string]int{}, lost: map[string]int{}, hooks: map[string]func(){}}
}

func (f *fakeAPI) Droplets(ctx context.Context, name string) ([]godo.Droplet, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.step(ctx, "ListDroplets"); err != nil {
		return nil, err
	}
	var out []godo.Droplet
	for _, droplet := range f.droplets {
		if droplet.settle > 0 {
			droplet.settle--
			if droplet.settle == 0 {
				droplet.Status = statusActive
			}
		}
		if droplet.Name == name {
			out = append(out, droplet.Droplet)
		}
	}
	return out, nil
}

func (f *fakeAPI) CreateDroplet(ctx context.Context, req *godo.DropletCreateRequest) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.step(ctx, "CreateDroplet"); err != nil {
		return err
	}
	f.seq++
	droplet := &fakeDroplet{settle: 2}
	droplet.ID, droplet.Name, droplet.Status = f.seq, req.Name, "new"
	droplet.Tags = slices.Clone(req.Tags)
	f.droplets = append(f.droplets, droplet)
	for _, attach := range req.Volumes {
		for _, volume := range f.volumes {
			if volume.ID == attach.ID {
				volume.DropletIDs = append(volume.DropletIDs, droplet.ID)
			}
		}
	}
	return f.after("CreateDroplet")
}

func (f *fakeAPI) DeleteDroplet(ctx context.Context, id int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.step(ctx, "DeleteDroplet"); err != nil {
		return err
	}
	before := len(f.droplets)
	f.droplets = slices.DeleteFunc(f.droplets, func(d *fakeDroplet) bool { return d.ID == id })
	if len(f.droplets) == before {
		return missingError{what: "droplet"}
	}
	for _, volume := range f.volumes {
		volume.DropletIDs = slices.DeleteFunc(
			volume.DropletIDs,
			func(d int) bool { return d == id },
		)
	}
	return nil
}

func (f *fakeAPI) Volumes(ctx context.Context, name string) ([]godo.Volume, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.step(ctx, "ListVolumes"); err != nil {
		return nil, err
	}
	var out []godo.Volume
	for _, volume := range f.volumes {
		if volume.Name == name {
			clone := *volume
			clone.DropletIDs = slices.Clone(volume.DropletIDs)
			out = append(out, clone)
		}
	}
	return out, nil
}

func (f *fakeAPI) CreateVolume(
	ctx context.Context,
	req *godo.VolumeCreateRequest,
) (*godo.Volume, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.step(ctx, "CreateVolume"); err != nil {
		return nil, err
	}
	f.seq++
	volume := &godo.Volume{
		ID:        fmt.Sprintf("vol-%d", f.seq),
		Name:      req.Name,
		Tags:      slices.Clone(req.Tags),
		CreatedAt: time.Unix(int64(f.seq), 0),
	}
	f.volumes = append(f.volumes, volume)
	if err := f.after("CreateVolume"); err != nil {
		return nil, err
	}
	clone := *volume
	return &clone, nil
}

func (f *fakeAPI) DetachVolume(ctx context.Context, volumeID string, dropletID int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.step(ctx, "DetachVolume"); err != nil {
		return err
	}
	for _, volume := range f.volumes {
		if volume.ID == volumeID {
			volume.DropletIDs = slices.DeleteFunc(
				volume.DropletIDs,
				func(d int) bool { return d == dropletID },
			)
		}
	}
	return nil
}

func (f *fakeAPI) DeleteVolume(ctx context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.step(ctx, "DeleteVolume"); err != nil {
		return err
	}
	for _, volume := range f.volumes {
		if volume.ID == id && len(volume.DropletIDs) > 0 {
			return errors.New("volume is attached")
		}
	}
	before := len(f.volumes)
	f.volumes = slices.DeleteFunc(f.volumes, func(v *godo.Volume) bool { return v.ID == id })
	if len(f.volumes) == before {
		return missingError{what: "volume"}
	}
	return nil
}

func (f *fakeAPI) AllDroplets(_ context.Context) ([]godo.Droplet, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []godo.Droplet
	for _, droplet := range f.droplets {
		out = append(out, droplet.Droplet)
	}
	return out, nil
}

func (f *fakeAPI) AllVolumes(_ context.Context) ([]godo.Volume, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []godo.Volume
	for _, volume := range f.volumes {
		out = append(out, *volume)
	}
	return out, nil
}

func (f *fakeAPI) fail(step string) { f.locked(func() { f.failed[step]++ }) }

func (f *fakeAPI) loseReply(step string) { f.locked(func() { f.lost[step]++ }) }

func (f *fakeAPI) interrupt(
	step string,
	cancel func(),
) {
	f.locked(func() { f.hooks[step] = cancel })
}

func (f *fakeAPI) clear() {
	f.locked(func() {
		clear(f.failed)
		clear(f.lost)
		clear(f.hooks)
	})
}

func (f *fakeAPI) locked(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn()
}

func (f *fakeAPI) step(ctx context.Context, name string) error {
	if hook := f.hooks[name]; hook != nil {
		delete(f.hooks, name)
		f.mu.Unlock()
		hook()
		f.mu.Lock()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.failed[name] > 0 {
		f.failed[name]--
		return fmt.Errorf("%s: %w", name, machinetest.ErrInjected)
	}
	return nil
}

func (f *fakeAPI) after(name string) error {
	if f.lost[name] > 0 {
		f.lost[name]--
		return fmt.Errorf("%s: reply lost: %w", name, machinetest.ErrInjected)
	}
	return nil
}

func (f *fakeAPI) billable() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, droplet := range f.droplets {
		out = append(out, fmt.Sprintf("droplet-%d", droplet.ID))
	}
	for _, volume := range f.volumes {
		out = append(out, volume.ID)
	}
	slices.Sort(out)
	return out
}

func TestConformanceAgainstFakeAPI(t *testing.T) {
	api := newFakeAPI()
	backoff := machine.Backoff{Initial: time.Millisecond, Max: 2 * time.Millisecond}
	driver := func(machineID string) *Driver {
		machineID = machinePrefix + machineID
		return &Driver{
			API:        api,
			Name:       machineID,
			Region:     testRegion,
			DiskSizeGB: 30,
			Backoff:    backoff,
			Request: func() (*godo.DropletCreateRequest, error) {
				return &godo.DropletCreateRequest{Name: machineID, Region: testRegion}, nil
			},
		}
	}
	released := func(t *testing.T, machineID string) {
		t.Helper()
		d := driver(machineID)
		volume, err := api.CreateVolume(t.Context(), &godo.VolumeCreateRequest{Name: d.Name})
		if err != nil {
			t.Fatal(err)
		}
		if err := d.createDroplet(t.Context(), volume.ID, ""); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if _, err := api.Droplets(t.Context(), d.Name); err != nil {
				t.Fatal(err)
			}
		}
	}
	machinetest.Conformance(t, machinetest.Harness{
		Engine: func(_ *testing.T, machineID, folder string) *machine.Engine {
			return &machine.Engine{
				Driver:    driver(machineID),
				MachineID: machinePrefix + machineID,
				Folder:    folder,
				Backoff:   backoff,
			}
		},
		Billable:      func(*testing.T) []string { return api.billable() },
		Legacy:        released,
		Duplicate:     released,
		StartReplaces: true,
		Faults: &machinetest.Faults{
			CreateSteps: []string{"CreateVolume", "CreateDroplet"},
			DeleteSteps: []string{"DeleteDroplet", "DeleteVolume", "DetachVolume"},
			FindStep:    "ListVolumes",
			Fail:        api.fail,
			LoseReply:   api.loseReply,
			Interrupt:   api.interrupt,
			Clear:       api.clear,
		},
		Timeout: 10 * time.Second,
	})
}
