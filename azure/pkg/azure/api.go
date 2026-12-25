package azure

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/compute/armcompute/v8"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v10"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/lib/machine"
)

const (
	tagAttempt     = "devsy-attempt"
	machinePrefix  = "devsy-"
	powerStateCode = "PowerState/"
)

type armAPI struct {
	provider    *AzureProvider
	subnetID    string
	publicIPID  string
	nsgID       string
	interfaceID string
}

func NewAPI(provider *AzureProvider) API {
	return &armAPI{provider: provider}
}

func NewEngine(provider *AzureProvider) *machine.Engine {
	return &machine.Engine{
		Driver:    &Driver{API: NewAPI(provider), Name: provider.Config.MachineID},
		MachineID: provider.Config.MachineID,
		Folder:    provider.Config.MachineFolder,
		Logf:      log.Debugf,
		Warnf:     log.Warnf,
	}
}

func Stop(ctx context.Context, engine *machine.Engine, api API) error {
	if err := engine.Stop(ctx); err != nil {
		return err
	}
	return api.Stop(ctx)
}

func isNotFound(err error) bool {
	respErr, ok := errors.AsType[*azcore.ResponseError](err)
	return ok && respErr.StatusCode == http.StatusNotFound
}

func found(err error) (bool, error) {
	if isNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

func finish[T any](ctx context.Context, poller *runtime.Poller[T], err error) error {
	if err != nil {
		return err
	}
	_, err = poller.PollUntilDone(ctx, nil)
	return err
}

func deleted[T any](ctx context.Context, poller *runtime.Poller[T], err error) error {
	err = finish(ctx, poller, err)
	if isNotFound(err) {
		return nil
	}
	return err
}

func powerState(statuses []*armcompute.InstanceViewStatus) PowerState {
	for _, status := range statuses {
		if status == nil || status.Code == nil {
			continue
		}
		state, ok := strings.CutPrefix(*status.Code, powerStateCode)
		if !ok {
			continue
		}
		switch state {
		case "running":
			return PowerRunning
		case "deallocated", "stopped":
			return PowerStopped
		case "deallocating", "stopping":
			return PowerStopping
		}
	}
	return PowerTransitional
}

func requireID(id *string) (string, error) {
	if id == nil || *id == "" {
		return "", errors.New("azure returned a resource without an id")
	}
	return *id, nil
}

func (a *armAPI) Machine(ctx context.Context) (MachineInfo, bool, error) {
	client, err := a.vms()
	if err != nil {
		return MachineInfo{}, false, err
	}
	cfg := a.provider.Config
	vm, err := client.Get(ctx, cfg.ResourceGroup, cfg.MachineID, nil)
	if ok, err := found(err); !ok {
		return MachineInfo{}, false, err
	}
	view, err := client.InstanceView(ctx, cfg.ResourceGroup, cfg.MachineID, nil)
	if ok, err := found(err); !ok {
		return MachineInfo{}, false, err
	}
	return MachineInfo{State: powerState(view.Statuses), Attempt: markOf(vm.Tags)}, true, nil
}

func markOf(tags map[string]*string) string {
	if value := tags[tagAttempt]; value != nil {
		return *value
	}
	return ""
}

func markedProvider(provider *AzureProvider, attempt string) *AzureProvider {
	if attempt == "" {
		return provider
	}
	cfg := *provider.Config
	cfg.Tags = maps.Clone(cfg.Tags)
	if cfg.Tags == nil {
		cfg.Tags = map[string]*string{}
	}
	cfg.Tags[tagAttempt] = &attempt
	marked := *provider
	marked.Config = &cfg
	return &marked
}

func (a *armAPI) Mark(ctx context.Context, part string) (string, error) {
	if part == PartDisk {
		return "", nil
	}
	if part == PartSubnet {
		part = PartVirtualNetwork
	}
	get, ok := a.getters()[part]
	if !ok {
		return "", fmt.Errorf("unknown part %q", part)
	}
	tags, err := get(ctx)
	if isNotFound(err) {
		return "", nil
	}
	return markOf(tags), err
}

func (a *armAPI) Start(ctx context.Context) error {
	client, err := a.vms()
	if err != nil {
		return err
	}
	cfg := a.provider.Config
	poller, err := client.BeginStart(ctx, cfg.ResourceGroup, cfg.MachineID, nil)
	return finish(ctx, poller, err)
}

func (a *armAPI) Stop(ctx context.Context) error {
	client, err := a.vms()
	if err != nil {
		return err
	}
	cfg := a.provider.Config
	poller, err := client.BeginDeallocate(ctx, cfg.ResourceGroup, cfg.MachineID, nil)
	return finish(ctx, poller, err)
}

func (a *armAPI) Exists(ctx context.Context, part string) (bool, error) {
	get, ok := a.getters()[part]
	if !ok {
		return false, fmt.Errorf("unknown part %q", part)
	}
	_, err := get(ctx)
	return found(err)
}

func (a *armAPI) Delete(ctx context.Context, part string) error {
	switch part {
	case PartMachine:
		client, err := a.vms()
		if err != nil {
			return err
		}
		cfg := a.provider.Config
		poller, err := client.BeginDelete(ctx, cfg.ResourceGroup, cfg.MachineID, nil)
		return deleted(ctx, poller, err)
	case PartDisk:
		return a.deleteDisk(ctx)
	case PartSubnet, PartVirtualNetwork:
		return a.deleteNetwork(ctx, part)
	}
	return a.deleteNetworkPart(ctx, part)
}

func (a *armAPI) Create(ctx context.Context, part, attempt string) error {
	a.provider = markedProvider(a.provider, attempt)
	steps := map[string]func(context.Context) error{
		PartVirtualNetwork: a.createNetwork,
		PartSubnet:         a.createSubnet,
		PartPublicIP:       a.createAddress,
		PartSecurityGroup:  a.createSecurityGroup,
		PartInterface:      a.createInterface,
		PartMachine:        a.createMachine,
		PartRole:           a.assignRole,
	}
	step, ok := steps[part]
	if !ok {
		return fmt.Errorf("unknown part %q", part)
	}
	return step(ctx)
}

func (a *armAPI) Machines(ctx context.Context) ([]string, error) {
	client, err := a.vms()
	if err != nil {
		return nil, err
	}
	pager := client.NewListPager(a.provider.Config.ResourceGroup, nil)
	var out []string
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, vm := range page.Value {
			if vm != nil && vm.Name != nil && strings.HasPrefix(*vm.Name, machinePrefix) {
				out = append(out, *vm.Name)
			}
		}
	}
	return out, nil
}

func (a *armAPI) vms() (*armcompute.VirtualMachinesClient, error) {
	p := a.provider
	return armcompute.NewVirtualMachinesClient(p.Config.SubscriptionID, p.Cred, p.ClientOptions)
}

func (a *armAPI) deleteDisk(ctx context.Context) error {
	p := a.provider
	client, err := armcompute.NewDisksClient(p.Config.SubscriptionID, p.Cred, p.ClientOptions)
	if err != nil {
		return err
	}
	poller, err := client.BeginDelete(
		ctx,
		p.Config.ResourceGroup,
		p.Config.MachineID+"-disk",
		nil,
	)
	return deleted(ctx, poller, err)
}

func (a *armAPI) deleteNetwork(ctx context.Context, part string) error {
	p := a.provider
	group, vnet := p.Config.ResourceGroup, p.Config.MachineID+"-vnet"
	sub, cred, opts := p.Config.SubscriptionID, p.Cred, p.ClientOptions
	if part == PartVirtualNetwork {
		client, err := armnetwork.NewVirtualNetworksClient(sub, cred, opts)
		if err != nil {
			return err
		}
		poller, err := client.BeginDelete(ctx, group, vnet, nil)
		return deleted(ctx, poller, err)
	}
	client, err := armnetwork.NewSubnetsClient(sub, cred, opts)
	if err != nil {
		return err
	}
	poller, err := client.BeginDelete(ctx, group, vnet, p.Config.MachineID+"-subnet", nil)
	return deleted(ctx, poller, err)
}

func (a *armAPI) deleteNetworkPart(ctx context.Context, part string) error {
	p := a.provider
	group, name := p.Config.ResourceGroup, p.Config.MachineID
	sub, cred, opts := p.Config.SubscriptionID, p.Cred, p.ClientOptions
	switch part {
	case PartInterface:
		client, err := armnetwork.NewInterfacesClient(sub, cred, opts)
		if err != nil {
			return err
		}
		poller, err := client.BeginDelete(ctx, group, name+"-nic", nil)
		return deleted(ctx, poller, err)
	case PartSecurityGroup:
		client, err := armnetwork.NewSecurityGroupsClient(sub, cred, opts)
		if err != nil {
			return err
		}
		poller, err := client.BeginDelete(ctx, group, name+"-nsg", nil)
		return deleted(ctx, poller, err)
	case PartPublicIP:
		client, err := armnetwork.NewPublicIPAddressesClient(sub, cred, opts)
		if err != nil {
			return err
		}
		poller, err := client.BeginDelete(ctx, group, name+"-public-ip", nil)
		return deleted(ctx, poller, err)
	}
	return fmt.Errorf("unknown part %q", part)
}

func (a *armAPI) createSubnet(ctx context.Context) error {
	subnet, err := createSubnets(ctx, a.provider)
	if err != nil {
		return err
	}
	a.subnetID, err = requireID(subnet.ID)
	return err
}

func (a *armAPI) createAddress(ctx context.Context) error {
	publicIP, err := createPublicIP(ctx, a.provider)
	if err != nil {
		return err
	}
	a.publicIPID, err = requireID(publicIP.ID)
	return err
}

func (a *armAPI) createSecurityGroup(ctx context.Context) error {
	nsg, err := createNetworkSecurityGroup(ctx, a.provider)
	if err != nil {
		return err
	}
	a.nsgID, err = requireID(nsg.ID)
	return err
}

func (a *armAPI) createMachine(ctx context.Context) error {
	_, err := createVirtualMachine(ctx, a.provider, a.interfaceID)
	return err
}

func (a *armAPI) assignRole(ctx context.Context) error {
	return assignVMSelfContributorRole(ctx, a.provider)
}

func (a *armAPI) getters() map[string]func(context.Context) (map[string]*string, error) {
	p := a.provider
	group, name := p.Config.ResourceGroup, p.Config.MachineID
	sub, cred, opts := p.Config.SubscriptionID, p.Cred, p.ClientOptions
	return map[string]func(context.Context) (map[string]*string, error){
		PartVirtualNetwork: func(ctx context.Context) (map[string]*string, error) {
			c, err := armnetwork.NewVirtualNetworksClient(sub, cred, opts)
			if err != nil {
				return nil, err
			}
			res, err := c.Get(ctx, group, name+"-vnet", nil)
			return res.Tags, err
		},
		PartSubnet: func(ctx context.Context) (map[string]*string, error) {
			c, err := armnetwork.NewSubnetsClient(sub, cred, opts)
			if err == nil {
				_, err = c.Get(ctx, group, name+"-vnet", name+"-subnet", nil)
			}
			return nil, err
		},
		PartPublicIP: func(ctx context.Context) (map[string]*string, error) {
			c, err := armnetwork.NewPublicIPAddressesClient(sub, cred, opts)
			if err != nil {
				return nil, err
			}
			res, err := c.Get(ctx, group, name+"-public-ip", nil)
			return res.Tags, err
		},
		PartSecurityGroup: func(ctx context.Context) (map[string]*string, error) {
			c, err := armnetwork.NewSecurityGroupsClient(sub, cred, opts)
			if err != nil {
				return nil, err
			}
			res, err := c.Get(ctx, group, name+"-nsg", nil)
			return res.Tags, err
		},
		PartInterface: func(ctx context.Context) (map[string]*string, error) {
			c, err := armnetwork.NewInterfacesClient(sub, cred, opts)
			if err != nil {
				return nil, err
			}
			res, err := c.Get(ctx, group, name+"-nic", nil)
			return res.Tags, err
		},
		PartDisk: func(ctx context.Context) (map[string]*string, error) {
			c, err := armcompute.NewDisksClient(sub, cred, opts)
			if err == nil {
				_, err = c.Get(ctx, group, name+"-disk", nil)
			}
			return nil, err
		},
	}
}

func (a *armAPI) createNetwork(ctx context.Context) error {
	exists, err := a.Exists(ctx, PartVirtualNetwork)
	if err != nil || exists {
		return err
	}
	_, err = createVirtualNetwork(ctx, a.provider)
	return err
}

func (a *armAPI) createInterface(ctx context.Context) error {
	nic, err := createNetWorkInterface(ctx, a.provider, networkInterfaceParams{
		subnetID:               a.subnetID,
		publicIPID:             a.publicIPID,
		networkSecurityGroupID: a.nsgID,
	})
	if err != nil {
		return err
	}
	a.interfaceID, err = requireID(nic.ID)
	return err
}
