package aws

import (
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/stretchr/testify/require"
)

const releasedProviderEnv = "DEVSY_TEST_RELEASED_AWS_PROVIDER"

func releasedCreate(t *testing.T, binary, machineID, folder string) {
	t.Helper()
	t.Setenv("MACHINE_ID", machineID)
	t.Setenv("MACHINE_FOLDER", folder)
	cmd := exec.CommandContext( //nolint:gosec // the test operator chooses the released binary
		t.Context(), binary, "create",
	)
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

func TestMachinesFromReleasedProvider(t *testing.T) {
	binary := os.Getenv(releasedProviderEnv)
	if binary == "" {
		t.Skipf(
			"%s is not set; point it at a released devsy-provider-aws binary",
			releasedProviderEnv,
		)
	}
	for _, creates := range []int{1, 2} {
		name := "created-once"
		if creates == 2 {
			name = "created-twice"
		}
		t.Run(name, func(t *testing.T) {
			sim := newSimulator(t)
			folder := t.TempDir()
			baseline := sim.billable(t)
			for range creates {
				releasedCreate(t, binary, name, folder)
			}
			made := len(sim.billable(t)) - len(baseline)
			require.GreaterOrEqual(
				t,
				made,
				creates,
				"the released provider made nothing the test can see",
			)

			requireReleasedLifecycle(t, sim, name, folder)
			require.Equal(t, baseline, sim.billable(t), "delete left parts of a released machine")
		})
	}
}

func requireReleasedLifecycle(t *testing.T, sim *simulator, name, folder string) {
	t.Helper()
	engine := func() *machine.Engine { return sim.engine(t, name, folder) }
	requireStatus := func(want machine.Status) {
		t.Helper()
		got, err := engine().Status(t.Context())
		require.NoError(t, err)
		require.Equal(t, want, got)
	}

	requireStatus(machine.StatusRunning)
	provider, err := NewProvider(t.Context(), true)
	require.NoError(t, err)
	running, err := GetDevsyRunningInstance(
		t.Context(),
		provider.AwsConfig,
		provider.Config.MachineID,
	)
	require.NoError(t, err, "command must find the released machine")
	require.NotEmpty(t, running.InstanceID)

	before := sim.billable(t)
	err = engine().Create(t.Context())
	require.ErrorIs(t, err, machine.ErrExists)
	require.True(
		t,
		slices.Equal(before, sim.billable(t)),
		"create changed a released machine",
	)

	require.NoError(t, engine().Stop(t.Context()))
	requireStatus(machine.StatusStopped)
	require.NoError(t, engine().Start(t.Context()))
	requireStatus(machine.StatusRunning)
	deleteReleasedMachine(t, engine, provider)
	requireStatus(machine.StatusNotFound)
}

func deleteReleasedMachine(t *testing.T, engine func() *machine.Engine, provider *AwsProvider) {
	t.Helper()
	found, err := (&Driver{Provider: provider}).Find(t.Context())
	require.NoError(t, err)
	err = engine().Delete(t.Context())
	if len(found) == 1 {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, machine.ErrAmbiguous)
	svc := ec2.NewFromConfig(provider.AwsConfig)
	for _, extra := range found[1:] {
		_, err = svc.TerminateInstances(t.Context(), &ec2.TerminateInstancesInput{
			InstanceIds: []string{extra.ID},
		})
		require.NoError(t, err)
	}
	require.NoError(t, engine().Delete(t.Context()))
}
