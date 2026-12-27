package hetzner

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/devsy/pkg/ssh"
	"github.com/devsy-org/providers/hetzner/pkg/options"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

const shutdownTimeout = time.Minute

func NewClient(opts *options.Options) *hcloud.Client {
	settings := []hcloud.ClientOption{
		hcloud.WithToken(opts.Token),
		hcloud.WithApplication("devsy-provider-hetzner", ""),
	}
	if opts.Endpoint != "" {
		settings = append(settings, hcloud.WithEndpoint(opts.Endpoint))
	}
	return hcloud.NewClient(settings...)
}

func NewDriver(opts *options.Options) *Driver {
	return &Driver{
		Client:      NewClient(opts),
		Name:        opts.MachineID,
		Location:    opts.Region,
		ServerType:  opts.MachineType,
		Image:       opts.DiskImage,
		DiskSizeGB:  opts.DiskSize,
		OnMachine:   onMachine(opts),
		PublicKey:   func() (string, error) { return publicKey(opts.MachineFolder) },
		Ready:       sshReady(opts.MachineFolder),
		ShutdownFor: shutdownTimeout,
	}
}

func NewEngine(opts *options.Options) *machine.Engine {
	return &machine.Engine{
		Driver:    NewDriver(opts),
		MachineID: opts.MachineID,
		Folder:    opts.MachineFolder,
		NoWait:    onMachine(opts),
		Logf:      log.Debugf,
		Warnf:     log.Warnf,
	}
}

func StopMachine(ctx context.Context, opts *options.Options) error {
	driver := NewDriver(opts)
	engine := NewEngine(opts)
	engine.Driver = driver
	if driver.OnMachine {
		if err := exec.CommandContext(ctx, "sync").Run(); err != nil {
			log.Debugf("sync before stopping: %v", err)
		}
	}
	if err := engine.Stop(ctx); err != nil {
		return err
	}
	return driver.Stop(ctx, machine.Instance{})
}

func onMachine(opts *options.Options) bool {
	if opts.MachineFolder == "" {
		return true
	}
	hostname, err := os.Hostname()
	return err == nil && strings.EqualFold(hostname, opts.MachineID)
}

func publicKey(folder string) (string, error) {
	encoded, err := ssh.GetPublicKeyBase(folder)
	if err != nil {
		return "", fmt.Errorf("load public key: %w", err)
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("decode public key: %w", err)
	}
	return string(decoded), nil
}

func sshReady(folder string) func(context.Context, string) error {
	return func(ctx context.Context, address string) error {
		if address == "" {
			return errors.New("the server has no public IPv4 address")
		}
		key, err := ssh.GetPrivateKeyRawBase(folder)
		if err != nil {
			return fmt.Errorf("load private key: %w", err)
		}
		spec := machine.WaitSpec{
			What:    "server " + address + " to finish its first boot",
			Timeout: machine.DefaultTimeouts().Create,
			Backoff: machine.Backoff{Initial: 2 * time.Second, Max: 5 * time.Second},
		}
		return machine.Wait(ctx, spec, func(ctx context.Context) (bool, error) {
			client, err := ssh.NewSSHClient(Username, net.JoinHostPort(address, "22"), key)
			if err != nil {
				log.Debugf("server not reachable yet: %v", err)
				return false, nil
			}
			defer func() { _ = client.Close() }()
			err = ssh.Run(ctx, ssh.RunOptions{Client: client, Command: "test -f " + readyFile})
			return err == nil, nil
		})
	}
}
