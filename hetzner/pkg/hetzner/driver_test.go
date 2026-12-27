package hetzner

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/devsy-org/providers/hetzner/pkg/options"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/devsy-org/providers/lib/machine/machinetest"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (f *fakeCloud) engine(_ *testing.T, machineID, folder string) *machine.Engine {
	backoff := machine.Backoff{Initial: time.Millisecond, Max: 5 * time.Millisecond}
	return &machine.Engine{
		Driver: &Driver{
			Client: hcloud.NewClient(
				hcloud.WithToken("test-token"),
				hcloud.WithEndpoint(f.url),
				hcloud.WithRetryOpts(hcloud.RetryOpts{
					BackoffFunc: hcloud.ConstantBackoff(time.Millisecond),
				}),
				hcloud.WithPollOpts(hcloud.PollOpts{
					BackoffFunc: hcloud.ConstantBackoff(time.Millisecond),
				}),
			),
			Name:        machineID,
			Location:    "nbg1",
			ServerType:  "cx33",
			Image:       "docker-ce",
			DiskSizeGB:  30,
			PublicKey:   func() (string, error) { return "ssh-rsa " + machineID + " test\n", nil },
			Ready:       func(context.Context, string) error { return nil },
			ShutdownFor: time.Second,
			Backoff:     backoff,
		},
		MachineID: machineID,
		Folder:    folder,
		Backoff:   backoff,
		Timeouts: machine.Timeouts{
			Create:  5 * time.Second,
			Start:   5 * time.Second,
			Stop:    5 * time.Second,
			Delete:  5 * time.Second,
			Cleanup: 5 * time.Second,
		},
	}
}

func (f *fakeCloud) billable(*testing.T) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, s := range f.servers {
		out = append(out, "server:"+strconv.FormatInt(s.ID, 10))
	}
	for _, v := range f.volumes {
		out = append(out, "volume:"+strconv.FormatInt(v.ID, 10))
	}
	return out
}

func (f *fakeCloud) set(values map[string]int, step string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	values[step]++
}

func TestConformance(t *testing.T) {
	cloud := newFakeCloud(t)
	machinetest.Conformance(t, machinetest.Harness{
		Engine:        cloud.engine,
		Billable:      cloud.billable,
		UniqueNames:   true,
		StartReplaces: true,
		Faults: &machinetest.Faults{
			CreateSteps: []string{"create_key", "create_volume", "create_server"},
			DeleteSteps: []string{"delete_server", "delete_volume", "delete_key"},
			FindStep:    "list_volumes",
			Fail:        func(step string) { cloud.set(cloud.failed, step) },
			LoseReply:   func(step string) { cloud.set(cloud.lost, step) },
			Interrupt: func(step string, cancel func()) {
				cloud.mu.Lock()
				defer cloud.mu.Unlock()
				cloud.hooks[step] = cancel
			},
			Clear: func() {
				cloud.mu.Lock()
				defer cloud.mu.Unlock()
				clear(cloud.failed)
				clear(cloud.lost)
				clear(cloud.hooks)
			},
		},
		Timeout: 20 * time.Second,
	})
}

func TestStopRemovesServerAndStartReattachesTheVolume(t *testing.T) {
	cloud := newFakeCloud(t)
	engine := cloud.engine(t, "devsy-a", t.TempDir())
	ctx := t.Context()
	require.NoError(t, engine.Create(ctx))
	require.Len(t, cloud.servers, 1)
	require.Len(t, cloud.volumes, 1)
	volume := cloud.volumes[0].ID
	attempt := cloud.volumes[0].Labels[labelAttempt]
	require.NotEmpty(t, attempt)
	assert.Contains(t, cloud.userData[cloud.servers[0].ID],
		"scsi-0HC_Volume_"+strconv.FormatInt(volume, 10))

	require.NoError(t, engine.Stop(ctx))
	assert.Empty(t, cloud.servers)
	assert.Len(t, cloud.volumes, 1)
	assert.Contains(t, cloud.calls, "shutdown")

	driver, ok := engine.Driver.(*Driver)
	require.True(t, ok)
	driver.Location = "fsn1"
	require.NoError(t, engine.Start(ctx))
	require.Len(t, cloud.servers, 1)
	assert.Equal(t, "nbg1", cloud.servers[0].Location.Name)
	assert.Equal(t, []int64{volume}, cloud.servers[0].Volumes)
	assert.Equal(t, attempt, cloud.servers[0].Labels[labelAttempt])

	require.NoError(t, engine.Delete(ctx))
	assert.Empty(t, cloud.servers)
	assert.Empty(t, cloud.volumes)
	assert.Empty(t, cloud.keys)
}

func TestPoweredOffServerIsPoweredOnAndCanBeRemoved(t *testing.T) {
	cloud := newFakeCloud(t)
	engine := cloud.engine(t, "devsy-off", t.TempDir())
	ctx := t.Context()
	require.NoError(t, engine.Create(ctx))
	cloud.servers[0].Status = "off"

	require.NoError(t, engine.Start(ctx))
	assert.Equal(t, "running", cloud.servers[0].Status)
	assert.Contains(t, cloud.calls, "poweron")

	cloud.servers[0].Status = "off"
	driver, ok := engine.Driver.(*Driver)
	require.True(t, ok)
	require.NoError(t, driver.Stop(ctx, machine.Instance{}))
	assert.Empty(t, cloud.servers)
	assert.Len(t, cloud.volumes, 1)
}

func TestStopOnTheMachineRemovesTheServerWithoutShuttingItDownFirst(t *testing.T) {
	cases := map[string]func(cloud *fakeCloud, driver *Driver){
		"told by hostname": func(_ *fakeCloud, driver *Driver) { driver.OnMachine = true },
		"told by address": func(cloud *fakeCloud, _ *Driver) {
			cloud.servers[0].PublicNet.IPv4.IP = "127.0.0.1"
		},
	}
	for name, onMachine := range cases {
		t.Run(name, func(t *testing.T) {
			cloud := newFakeCloud(t)
			engine := cloud.engine(t, "devsy-self", t.TempDir())
			require.NoError(t, engine.Create(t.Context()))
			driver, ok := engine.Driver.(*Driver)
			require.True(t, ok)
			onMachine(cloud, driver)

			require.NoError(t, driver.Stop(t.Context(), machine.Instance{}))
			assert.Empty(t, cloud.servers)
			assert.Len(t, cloud.volumes, 1)
			assert.NotContains(t, cloud.calls, "shutdown")
		})
	}
}

func TestStopKeepsAServerThatHasNoDataVolume(t *testing.T) {
	cloud := newFakeCloud(t)
	engine := cloud.engine(t, "devsy-bare", t.TempDir())
	require.NoError(t, engine.Create(t.Context()))
	cloud.volumes = nil

	require.ErrorContains(t, engine.Stop(t.Context()), "no data volume")
	assert.Len(t, cloud.servers, 1)
}

func TestCreateRefusesAVolumeDevsyDidNotMake(t *testing.T) {
	cloud := newFakeCloud(t)
	cloud.volumes = []*schema.Volume{{ID: 900, Name: "devsy-mine"}}
	engine := cloud.engine(t, "devsy-mine", t.TempDir())

	require.ErrorIs(t, engine.Create(t.Context()), machine.ErrExists)
	require.Len(t, cloud.volumes, 1)
	assert.Empty(t, cloud.servers)
	assert.Empty(t, cloud.keys)

	require.NoError(t, engine.Delete(t.Context()))
	assert.Len(t, cloud.volumes, 1)
}

func TestCreateSaysWhenTheServerTypeIsSoldOut(t *testing.T) {
	cloud := newFakeCloud(t)
	cloud.failed["create_server"] = 1
	cloud.codes["create_server"] = "resource_unavailable"
	engine := cloud.engine(t, "devsy-full", t.TempDir())

	require.ErrorContains(t, engine.Create(t.Context()), "try another MACHINE_TYPE or REGION")
	assert.Empty(t, cloud.volumes)
	assert.Empty(t, cloud.keys)
}

func TestDefaultOptions(t *testing.T) {
	t.Setenv("HCLOUD_TOKEN", "t")
	t.Setenv("TOKEN", "")
	t.Setenv("MACHINE_ID", "devsy-a")
	for _, name := range []string{"REGION", "MACHINE_TYPE", "DISK_IMAGE", "DISK_SIZE"} {
		t.Setenv(name, "")
	}
	opts, err := options.FromEnv()
	require.NoError(t, err)
	assert.Equal(t, "nbg1", opts.Region)
	assert.Equal(t, "cx33", opts.MachineType)
	assert.Equal(t, "docker-ce", opts.DiskImage)
	assert.Equal(t, 30, opts.DiskSize)

	t.Setenv("DISK_SIZE", "5")
	_, err = options.FromEnv()
	require.ErrorContains(t, err, "at least 10")
}
