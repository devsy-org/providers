package aws

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsmiddleware "github.com/aws/aws-sdk-go-v2/aws/middleware"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/middleware"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/devsy-org/providers/lib/machine/machinetest"
	"github.com/stretchr/testify/require"
)

const (
	simulatorEndpointEnv = "DEVSY_TEST_AWS_ENDPOINT"
	simulatorBinaryEnv   = "DEVSY_TEST_MOTO_SERVER"
	simulatorRequiredEnv = "DEVSY_TEST_REQUIRE_SIMULATOR"
)

type apiFaults struct {
	mu     sync.Mutex
	failed map[string]int
	hooks  map[string]func()
	lost   map[string]int
}

func (f *apiFaults) loseReply(operation string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lost[operation]++
}

func (f *apiFaults) takeLost(operation string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.lost[operation] == 0 {
		return false
	}
	f.lost[operation]--
	return true
}

func (f *apiFaults) interrupt(operation string, cancel func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hooks[operation] = cancel
}

func (f *apiFaults) hook(operation string) func() {
	f.mu.Lock()
	defer f.mu.Unlock()
	hook := f.hooks[operation]
	delete(f.hooks, operation)
	return hook
}

func (f *apiFaults) fail(operation string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failed[operation]++
}

func (f *apiFaults) clear() {
	f.mu.Lock()
	defer f.mu.Unlock()
	clear(f.failed)
	clear(f.hooks)
	clear(f.lost)
}

func (f *apiFaults) take(operation string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failed[operation] == 0 {
		return false
	}
	f.failed[operation]--
	return true
}

func (f *apiFaults) install(stack *middleware.Stack) error {
	return stack.Initialize.Add(middleware.InitializeMiddlewareFunc(
		"DevsyTestFaults",
		func(
			ctx context.Context,
			in middleware.InitializeInput,
			next middleware.InitializeHandler,
		) (middleware.InitializeOutput, middleware.Metadata, error) {
			operation := awsmiddleware.GetOperationName(ctx)
			if hook := f.hook(operation); hook != nil {
				hook()
			}
			if f.take(operation) {
				return middleware.InitializeOutput{}, middleware.Metadata{}, &smithy.GenericAPIError{
					Code:    "InjectedFailure",
					Message: operation + " failed on purpose",
				}
			}
			out, metadata, err := next.HandleInitialize(ctx, in)
			if err == nil && f.takeLost(operation) {
				err = &smithy.GenericAPIError{
					Code:    "InjectedLostReply",
					Message: operation + " reply lost on purpose",
				}
			}
			return out, metadata, err
		},
	), middleware.Before)
}

func simulatorEndpoint(t *testing.T) string {
	t.Helper()
	if endpoint := os.Getenv(simulatorEndpointEnv); endpoint != "" {
		return endpoint
	}
	binary := os.Getenv(simulatorBinaryEnv)
	if binary == "" {
		binary, _ = exec.LookPath("moto_server")
	}
	if binary == "" {
		if os.Getenv(simulatorRequiredEnv) != "" {
			t.Fatalf("moto_server not found; install moto[server] or set %s", simulatorEndpointEnv)
		}
		t.Skipf("moto_server not found; install moto[server] or set %s", simulatorEndpointEnv)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	require.NoError(t, listener.Close())

	cmd := exec.Command( //nolint:gosec // the test operator chooses the simulator binary
		binary, "-H", "127.0.0.1", "-p", fmt.Sprint(port),
	)
	cmd.Env = append(os.Environ(), "MOTO_IAM_LOAD_MANAGED_POLICIES=true")
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	endpoint := fmt.Sprintf("http://127.0.0.1:%d", port)
	spec := machine.WaitSpec{
		What:    "moto to start",
		Timeout: time.Minute,
		Backoff: machine.Backoff{Initial: 100 * time.Millisecond},
	}
	err = machine.Wait(t.Context(), spec,
		func(ctx context.Context) (bool, error) {
			req, err := http.NewRequestWithContext(
				ctx,
				http.MethodGet,
				endpoint+"/moto-api/",
				http.NoBody,
			)
			if err != nil {
				return false, err
			}
			resp, doErr := http.DefaultClient.Do(req)
			if doErr != nil {
				return false, nil //nolint:nilerr // the server is not listening yet
			}
			return true, resp.Body.Close()
		})
	require.NoError(t, err)
	return endpoint
}

type simulator struct {
	faults *apiFaults
	client *ec2.Client
	ami    string
	subnet string
}

func newSimulator(t *testing.T) *simulator {
	t.Helper()
	endpoint := simulatorEndpoint(t)
	for key, value := range map[string]string{
		"AWS_ENDPOINT_URL":          endpoint,
		"AWS_REGION":                "us-east-1",
		"AWS_DEFAULT_REGION":        "us-east-1",
		"AWS_ACCESS_KEY_ID":         "test",
		"AWS_SECRET_ACCESS_KEY":     "test",
		"AWS_EC2_METADATA_DISABLED": "true",
		"AWS_INSTANCE_TYPE":         "t3.micro",
		"AWS_DISK_SIZE":             "40",
		"AWS_DATA_VOLUME_SIZE":      "10",
		"MACHINE_ID":                "bootstrap",
		"MACHINE_FOLDER":            t.TempDir(),
	} {
		t.Setenv(key, value)
	}
	sim := &simulator{
		faults: &apiFaults{
			failed: map[string]int{},
			hooks:  map[string]func(){},
			lost:   map[string]int{},
		},
	}
	cfg, err := awsConfig.LoadDefaultConfig(t.Context())
	if err != nil {
		t.Fatalf("load AWS config for the simulator: %v", err)
	}
	sim.client = ec2.NewFromConfig(cfg)

	images, err := sim.client.DescribeImages(t.Context(), &ec2.DescribeImagesInput{})
	require.NoError(t, err)
	require.NotEmpty(t, images.Images)
	sim.ami = aws.ToString(images.Images[0].ImageId)
	subnets, err := sim.client.DescribeSubnets(t.Context(), &ec2.DescribeSubnetsInput{})
	require.NoError(t, err)
	require.NotEmpty(t, subnets.Subnets)
	sim.subnet = aws.ToString(subnets.Subnets[0].SubnetId)
	t.Setenv("AWS_AMI", sim.ami)
	t.Setenv("AWS_SUBNET_ID", sim.subnet)
	return sim
}

func (s *simulator) engine(t *testing.T, machineID, folder string) *machine.Engine {
	t.Helper()
	t.Setenv("MACHINE_ID", machineID)
	t.Setenv("MACHINE_FOLDER", folder)
	provider, err := NewProvider(t.Context(), true)
	require.NoError(t, err)
	provider.AwsConfig.APIOptions = append(provider.AwsConfig.APIOptions, s.faults.install)
	engine := NewEngine(provider)
	engine.Backoff = machine.Backoff{Initial: 10 * time.Millisecond, Max: 50 * time.Millisecond}
	engine.Timeouts = machine.Timeouts{
		Create:  20 * time.Second,
		Start:   20 * time.Second,
		Stop:    20 * time.Second,
		Delete:  20 * time.Second,
		Cleanup: 20 * time.Second,
	}
	engine.Logf = t.Logf
	return engine
}

func (s *simulator) billable(t *testing.T) []string {
	t.Helper()
	var out []string
	out = append(out, s.billableInstances(t)...)
	pages := ec2.NewDescribeVolumesPaginator(s.client, &ec2.DescribeVolumesInput{
		Filters: []types.Filter{{Name: aws.String("tag:Name"), Values: []string{"devsy-data-*"}}},
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(t.Context())
		require.NoError(t, err)
		for _, volume := range page.Volumes {
			out = append(out, aws.ToString(volume.VolumeId))
		}
	}
	slices.Sort(out)
	return out
}

func (s *simulator) billableInstances(t *testing.T) []string {
	t.Helper()
	var out []string
	pages := ec2.NewDescribeInstancesPaginator(s.client, &ec2.DescribeInstancesInput{
		Filters: []types.Filter{{
			Name:   aws.String("instance-state-name"),
			Values: []string{statePending, stateRunning, stateStopping, stateStopped},
		}},
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(t.Context())
		require.NoError(t, err)
		for _, reservation := range page.Reservations {
			for _, inst := range reservation.Instances {
				out = append(out, aws.ToString(inst.InstanceId))
			}
		}
	}
	return out
}

func (s *simulator) releasedInstance(t *testing.T, machineID string) {
	t.Helper()
	name := "devsy-" + machineID
	_, err := s.client.RunInstances(t.Context(), &ec2.RunInstancesInput{
		ImageId:      aws.String(s.ami),
		InstanceType: types.InstanceTypeT3Micro,
		MinCount:     aws.Int32(1),
		MaxCount:     aws.Int32(1),
		SubnetId:     aws.String(s.subnet),
		TagSpecifications: []types.TagSpecification{{
			ResourceType: types.ResourceTypeInstance,
			Tags:         buildBaseTags(name, route53Zone{}),
		}},
	})
	require.NoError(t, err)
}

func TestConformanceAgainstSimulator(t *testing.T) {
	sim := newSimulator(t)
	machinetest.Conformance(t, machinetest.Harness{
		Engine:    sim.engine,
		Billable:  sim.billable,
		Legacy:    sim.releasedInstance,
		Duplicate: sim.releasedInstance,
		Faults: &machinetest.Faults{
			CreateSteps: []string{
				"CreateVolume",
				"RunInstances",
				"AttachVolume",
				"ModifyInstanceAttribute",
			},
			DeleteSteps: []string{"TerminateInstances", "DeleteVolume"},
			FindStep:    "DescribeInstances",
			Fail:        sim.faults.fail,
			Interrupt:   sim.faults.interrupt,
			LoseReply:   sim.faults.loseReply,
			Clear:       sim.faults.clear,
		},
		Timeout: 30 * time.Second,
	})
}
