package civo

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/civo/civogo"
	"github.com/devsy-org/providers/civo/pkg/options"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/pkg/errors"
)

type CivoToken struct {
	APIKey string `json:"apikey"`
	Region string `json:"region"`
}

var tokenJSON CivoToken

type CivoProvider struct {
	Config           *options.Options
	Client           *civogo.Client
	WorkingDirectory string
}

func NewProvider(withFolder bool) (*CivoProvider, error) {
	if err := loadTokenEnv(); err != nil {
		return nil, err
	}

	civoApiKey := os.Getenv("CIVO_API_KEY")
	if civoApiKey == "" {
		return nil, errors.Errorf("CIVO_API_KEY is not set")
	}

	civoRegion := os.Getenv("CIVO_REGION")
	if civoRegion == "" {
		return nil, errors.Errorf("CIVO_REGION is not set")
	}

	config, err := options.FromEnv(false, withFolder)
	if err != nil {
		return nil, err
	}

	client, err := civogo.NewClient(civoApiKey, civoRegion)
	if err != nil {
		return nil, err
	}

	// create provider
	provider := &CivoProvider{
		Config: config,
		Client: client,
	}

	return provider, nil
}

func loadTokenEnv() error {
	civoToken := os.Getenv("CIVO_TOKEN")
	if civoToken == "" {
		return nil
	}

	if err := json.Unmarshal([]byte(civoToken), &tokenJSON); err != nil {
		return err
	}

	if err := os.Setenv("CIVO_API_KEY", tokenJSON.APIKey); err != nil {
		return err
	}

	return os.Setenv("CIVO_REGION", tokenJSON.Region)
}

func AccessToken() (string, error) {
	// If the user is logged via token, just forward it
	civoToken := os.Getenv("CIVO_TOKEN")
	if civoToken != "" {
		return civoToken, nil
	}

	civoApiKey := os.Getenv("CIVO_API_KEY")
	if civoApiKey == "" {
		return "", errors.Errorf("CIVO_API_KEY is not set")
	}

	civoRegion := os.Getenv("CIVO_REGION")
	if civoRegion == "" {
		return "", errors.Errorf("CIVO_REGION is not set")
	}

	tokenJSON.APIKey = civoApiKey
	tokenJSON.Region = civoRegion

	//nolint:gosec // AccessToken is intentionally marshaled for provider use
	result, err := json.Marshal(tokenJSON)

	return string(result), err
}

func GetDevsyInstance(civoProvider *CivoProvider) (*civogo.Instance, error) {
	instances, err := (&Driver{Provider: civoProvider}).instances()
	if err != nil {
		return nil, err
	}
	if len(instances) == 0 {
		return nil, fmt.Errorf(
			"instance %s: %w",
			civoProvider.Config.MachineID,
			machine.ErrNotFound,
		)
	}
	newest := slices.MaxFunc(instances, func(a, b civogo.Instance) int {
		return a.CreatedAt.Compare(b.CreatedAt)
	})
	return &newest, nil
}
