package aws

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/lib/machine"
)

func create(ctx context.Context, providerAws *AwsProvider, tx *machine.Tx) error {
	cfg := providerAws.AwsConfig
	opts := providerAws.Config
	log.Debugf("creating instance: machine=%s type=%s ami=%s disk=%dGB",
		opts.MachineID, opts.MachineType, opts.DiskImage, opts.DiskSizeGB)

	subnet, err := GetSubnet(ctx, providerAws)
	if err != nil {
		return fmt.Errorf("determine subnet ID: %w", err)
	}

	dataVolumeID, err := precreateDataVolume(ctx, cfg, providerAws, subnet.availabilityZone, tx)
	if err != nil {
		return err
	}

	instance, r53Zone, err := buildRunInstancesInput(ctx, providerAws, subnet)
	if err != nil {
		return err
	}

	markInstance(instance, tx.Attempt())

	result, instanceID, err := runRecordedInstance(ctx, providerAws, tx, instance)
	if err != nil {
		return err
	}

	if err := attachRecordedVolume(
		ctx,
		providerAws,
		tx,
		volumeAttachment{instanceID, dataVolumeID},
	); err != nil {
		return err
	}

	if _, err := upsertRoute53ForInstance(
		ctx,
		providerAws,
		r53Zone,
		result.Instances[0],
	); err != nil {
		return fmt.Errorf("create Route53 record: %w", err)
	}

	log.Debugf("instance %s created", instanceID)
	return nil
}

func markInstance(input *ec2.RunInstancesInput, attempt string) {
	for i := range input.TagSpecifications {
		spec := &input.TagSpecifications[i]
		spec.Tags = append(spec.Tags, attemptTags(attempt)...)
	}
}

func runRecordedInstance(
	ctx context.Context,
	providerAws *AwsProvider,
	tx *machine.Tx,
	input *ec2.RunInstancesInput,
) (*ec2.RunInstancesOutput, string, error) {
	log.Debugf("launching EC2 instance")
	svc := ec2.NewFromConfig(providerAws.AwsConfig)
	result, instanceID, err := runInstances(ctx, svc, input, providerAws.Config.MachineID)
	if err != nil {
		return nil, "", err
	}
	if len(result.Instances) == 0 {
		return nil, "", errors.New("EC2 started no instance")
	}
	if err := tx.Record(machine.Resource{Kind: machine.KindInstance, ID: instanceID}); err != nil {
		return nil, "", err
	}
	log.Debugf("EC2 instance launched: %s", instanceID)
	return result, instanceID, nil
}

type volumeAttachment struct {
	instanceID string
	volumeID   string
}

func attachRecordedVolume(
	ctx context.Context,
	providerAws *AwsProvider,
	tx *machine.Tx,
	attachment volumeAttachment,
) error {
	instanceID, dataVolumeID := attachment.instanceID, attachment.volumeID
	if dataVolumeID == "" {
		return nil
	}
	if err := attachDataVolumeIfPresent(ctx, providerAws, instanceID, dataVolumeID); err != nil {
		return err
	}
	return tx.Forget(machine.Resource{Kind: kindVolume, ID: dataVolumeID})
}

func runInstances(
	ctx context.Context,
	svc *ec2.Client,
	input *ec2.RunInstancesInput,
	machineID string,
) (*ec2.RunInstancesOutput, string, error) {
	started := time.Now()
	result, err := svc.RunInstances(ctx, input)
	instanceID := ""
	if err == nil && len(result.Instances) > 0 {
		instanceID = aws.ToString(result.Instances[0].InstanceId)
	}
	logAWSStep(awsStep{
		operation:  "ec2.run_instances",
		machineID:  machineID,
		instanceID: instanceID,
		started:    started,
	}, err)
	return result, instanceID, err
}

// precreateDataVolume creates the volume before launch so its ID can be embedded
// in the user-data script for NVMe device resolution. Returns "" if none configured.
func precreateDataVolume(
	ctx context.Context,
	cfg aws.Config,
	providerAws *AwsProvider,
	az string,
	tx *machine.Tx,
) (string, error) {
	if !providerAws.Config.HasDataVolume() {
		return "", nil
	}
	dataVolumeID, err := createDataVolume(ctx, cfg, providerAws, az, tx)
	if err != nil {
		return "", err
	}
	providerAws.Config.DataVolumeID = dataVolumeID
	return dataVolumeID, nil
}

// attachDataVolumeIfPresent waits for the instance to be running, then attaches
// the pre-created volume. No-op if none configured.
func attachDataVolumeIfPresent(
	ctx context.Context,
	providerAws *AwsProvider,
	instanceID, dataVolumeID string,
) error {
	if dataVolumeID == "" {
		return nil
	}

	waiter := ec2.NewInstanceRunningWaiter(ec2.NewFromConfig(providerAws.AwsConfig))
	if err := waiter.Wait(ctx, &ec2.DescribeInstancesInput{
		InstanceIds: []string{instanceID},
	}, 5*time.Minute); err != nil {
		return fmt.Errorf("wait for instance %s to be running: %w", instanceID, err)
	}
	return attachDataVolume(ctx, providerAws, instanceID, dataVolumeID)
}

func buildRunInstancesInput(
	ctx context.Context,
	providerAws *AwsProvider,
	subnet subnetResult,
) (*ec2.RunInstancesInput, route53Zone, error) {
	devsySG, err := resolveSecurityGroups(ctx, providerAws, subnet.vpcID)
	if err != nil {
		return nil, route53Zone{}, err
	}
	userData, err := GetInjectKeypairScript(providerAws.Config)
	if err != nil {
		return nil, route53Zone{}, err
	}
	r53Zone, err := resolveRoute53Zone(ctx, providerAws)
	if err != nil {
		return nil, route53Zone{}, err
	}
	volSizeI32, err := validatedDiskSize(providerAws.Config.DiskSizeGB)
	if err != nil {
		return nil, route53Zone{}, err
	}
	cfg := providerAws.Config
	instance := &ec2.RunInstancesInput{
		ImageId:          aws.String(cfg.DiskImage),
		InstanceType:     types.InstanceType(cfg.MachineType),
		MinCount:         aws.Int32(1),
		MaxCount:         aws.Int32(1),
		SecurityGroupIds: devsySG,
		SubnetId:         aws.String(subnet.subnetID),
		MetadataOptions: &types.InstanceMetadataOptionsRequest{
			HttpEndpoint:            types.InstanceMetadataEndpointStateEnabled,
			HttpTokens:              types.HttpTokensStateRequired,
			HttpPutResponseHopLimit: aws.Int32(1),
		},
		BlockDeviceMappings: []types.BlockDeviceMapping{
			{
				DeviceName: aws.String(cfg.RootDevice),
				Ebs: &types.EbsBlockDevice{
					VolumeSize: &volSizeI32,
				},
			},
		},
		TagSpecifications: GetInstanceTags(providerAws, r53Zone),
		UserData:          &userData,
	}

	applyNestedVirtualization(providerAws, instance)
	applySpotInstance(providerAws, instance)

	if err := applyInstanceProfile(ctx, providerAws, instance); err != nil {
		return nil, route53Zone{}, err
	}

	return instance, r53Zone, nil
}

func resolveSecurityGroups(
	ctx context.Context,
	p *AwsProvider,
	subnetVPC string,
) ([]string, error) {
	vpcID := subnetVPC
	if vpcID == "" {
		vpcID = p.Config.VpcID
	}
	return GetDevsySecurityGroups(ctx, p, vpcID)
}

func resolveRoute53Zone(ctx context.Context, p *AwsProvider) (route53Zone, error) {
	if !p.Config.UseRoute53Hostnames {
		return route53Zone{}, nil
	}
	return GetDevsyRoute53Zone(ctx, p)
}

func validatedDiskSize(size int) (int32, error) {
	if size < 0 || size > math.MaxInt32 {
		return 0, fmt.Errorf("invalid disk size: %d", size)
	}
	return int32(size), nil //nolint:gosec // bounds checked above
}

func applyNestedVirtualization(providerAws *AwsProvider, instance *ec2.RunInstancesInput) {
	if !providerAws.Config.UseNestedVirtualization {
		return
	}
	log.Debugf("enabling nested virtualization")
	instance.CpuOptions = &types.CpuOptionsRequest{
		NestedVirtualization: types.NestedVirtualizationSpecificationEnabled,
	}
}

func applySpotInstance(providerAws *AwsProvider, instance *ec2.RunInstancesInput) {
	if !providerAws.Config.UseSpotInstance {
		return
	}
	log.Debugf("using spot instance (type: %s)", providerAws.Config.SpotInstanceType)
	spotOpts := &types.SpotMarketOptions{
		SpotInstanceType: types.SpotInstanceType(providerAws.Config.SpotInstanceType),
	}
	if providerAws.Config.SpotInstanceType == "persistent" {
		spotOpts.InstanceInterruptionBehavior = "stop"
	}
	instance.InstanceMarketOptions = &types.InstanceMarketOptionsRequest{
		MarketType:  "spot",
		SpotOptions: spotOpts,
	}
}

func upsertRoute53ForInstance(
	ctx context.Context,
	providerAws *AwsProvider,
	zone route53Zone,
	inst types.Instance,
) (string, error) {
	if zone.id == "" {
		return "", nil
	}
	hostname := providerAws.Config.MachineID + "." + zone.Name

	// recordIP is what the DNS record points at; publicIP is only set for a
	// public zone, where the record target is genuinely the instance's public
	// address. For a private zone the record points at the private IP, which
	// must not be reported back as Machine.PublicIP.
	recordIP := *inst.PrivateIpAddress
	publicIP := ""
	if !zone.private {
		svc := ec2.NewFromConfig(providerAws.AwsConfig)
		resolved, err := resolvePublicIP(ctx, svc, inst)
		if err != nil {
			return "", err
		}
		recordIP = resolved
		publicIP = resolved
	}

	log.Debugf("creating Route53 record: %s -> %s", hostname, recordIP)

	if err := UpsertDevsyRoute53Record(ctx, providerAws, route53Record{
		zoneID:   zone.id,
		hostname: hostname,
		ip:       recordIP,
	}); err != nil {
		return "", err
	}

	return publicIP, nil
}

func resolvePublicIP(
	ctx context.Context,
	svc *ec2.Client,
	inst types.Instance,
) (string, error) {
	if inst.PublicIpAddress != nil {
		return *inst.PublicIpAddress, nil
	}

	instanceID := *inst.InstanceId
	log.Debugf("waiting for public IP on instance %s", instanceID)

	waiter := ec2.NewInstanceRunningWaiter(svc)

	descOut, err := waiter.WaitForOutput(ctx, &ec2.DescribeInstancesInput{
		InstanceIds: []string{instanceID},
	}, 5*time.Minute)
	if err != nil {
		return "", fmt.Errorf("wait for instance running: %w", err)
	}

	if descOut.Reservations[0].Instances[0].PublicIpAddress == nil {
		return "", fmt.Errorf("instance %s has no public IP for public Route53 zone", instanceID)
	}

	return *descOut.Reservations[0].Instances[0].PublicIpAddress, nil
}
