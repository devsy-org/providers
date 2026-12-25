package azure

import (
	"context"
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v10"
	"github.com/devsy-org/providers/azure/pkg/options"
)

type AzureProvider struct {
	Config           *options.Options
	Cred             azcore.TokenCredential
	ClientOptions    *arm.ClientOptions
	WorkingDirectory string
}

func NewProvider() (*AzureProvider, error) {
	config, err := options.FromEnv(false)
	if err != nil {
		return nil, err
	}

	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("authentication failure: %w", err)
	}

	return &AzureProvider{
		Config: config,
		Cred:   cred,
	}, nil
}

func GetInstanceIP(ctx context.Context, azureProvider *AzureProvider) (string, error) {
	publicIPAddressClient, err := armnetwork.NewPublicIPAddressesClient(
		azureProvider.Config.SubscriptionID,
		azureProvider.Cred,
		azureProvider.ClientOptions,
	)
	if err != nil {
		return "", err
	}

	resource, err := publicIPAddressClient.Get(
		ctx,
		azureProvider.Config.ResourceGroup,
		azureProvider.Config.MachineID+"-public-ip",
		nil,
	)
	if err != nil {
		return "", err
	}

	return *resource.Properties.IPAddress, nil
}
