package cmd

import (
	"context"
	_ "embed"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"github.com/devsy-org/devsy/pkg/ssh"
	"github.com/devsy-org/providers/digitalocean/pkg/digitalocean"
	"github.com/devsy-org/providers/digitalocean/pkg/options"
	"github.com/digitalocean/godo"
	"github.com/spf13/cobra"
)

// CreateCmd holds the cmd flags
type CreateCmd struct{}

// NewCreateCmd defines a command
func NewCreateCmd() *cobra.Command {
	cmd := &CreateCmd{}
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create an instance",
		RunE: func(_ *cobra.Command, args []string) error {
			options, err := options.FromEnv(false)
			if err != nil {
				return err
			}

			return cmd.Run(context.Background(), options)
		},
	}

	return createCmd
}

// Run runs the command logic
func (cmd *CreateCmd) Run(ctx context.Context, options *options.Options) error {
	req, err := buildInstance(options)
	if err != nil {
		return err
	}

	diskSize, err := strconv.Atoi(options.DiskSize)
	if err != nil {
		return fmt.Errorf("parse disk size: %w", err)
	}

	return digitalocean.NewDigitalOcean(options.Token).Create(ctx, req, diskSize)
}

//go:embed userdata.sh
var userDataScript string

func GetInjectKeypairScript(machineFolder, machineID string) (string, error) {
	publicKeyBase, err := ssh.GetPublicKeyBase(machineFolder)
	if err != nil {
		return "", err
	}

	publicKey, err := base64.StdEncoding.DecodeString(publicKeyBase)
	if err != nil {
		return "", err
	}

	return strings.NewReplacer(
		"@MACHINE_ID@", machineID,
		"@PUBLIC_KEY@", string(publicKey),
	).Replace(userDataScript), nil
}

func buildInstance(options *options.Options) (*godo.DropletCreateRequest, error) {
	// generate ssh keys
	userData, err := GetInjectKeypairScript(options.MachineFolder, options.MachineID)
	if err != nil {
		return nil, err
	}

	// generate instance object
	instance := &godo.DropletCreateRequest{
		Name:   options.MachineID,
		Region: options.Region,
		Size:   options.MachineType,
		Image: godo.DropletCreateImage{
			Slug: options.DiskImage,
		},
		UserData: userData,
		Tags:     []string{"devsy"},
	}

	return instance, nil
}
