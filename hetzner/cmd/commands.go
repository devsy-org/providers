package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"

	"github.com/devsy-org/devsy/pkg/client"
	"github.com/devsy-org/devsy/pkg/ssh"
	"github.com/devsy-org/providers/hetzner/pkg/hetzner"
	"github.com/devsy-org/providers/hetzner/pkg/options"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

type action func(cmd *cobra.Command, opts *options.Options) error

func newCommand(use, short string, run action) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts, err := options.FromEnv()
			if err != nil {
				return err
			}
			return run(cmd, opts)
		},
	}
}

func newMachineCommand(use, short string, run action) *cobra.Command {
	return newCommand(use, short, func(cmd *cobra.Command, opts *options.Options) error {
		if err := opts.RequireMachine(); err != nil {
			return err
		}
		return run(cmd, opts)
	})
}

func NewInitCmd() *cobra.Command {
	return newCommand("init", "Check the API token",
		func(cmd *cobra.Command, opts *options.Options) error {
			_, _, err := hetzner.NewClient(opts).Server.List(cmd.Context(), hcloud.ServerListOpts{})
			if err != nil {
				return fmt.Errorf("check the Hetzner API token: %w", err)
			}
			return nil
		})
}

func NewCreateCmd() *cobra.Command {
	return newMachineCommand("create", "Create a machine",
		func(cmd *cobra.Command, opts *options.Options) error {
			return hetzner.NewEngine(opts).Create(cmd.Context())
		})
}

func NewDeleteCmd() *cobra.Command {
	return newMachineCommand("delete", "Delete a machine",
		func(cmd *cobra.Command, opts *options.Options) error {
			return hetzner.NewEngine(opts).Delete(cmd.Context())
		})
}

func NewStartCmd() *cobra.Command {
	return newMachineCommand("start", "Start a machine",
		func(cmd *cobra.Command, opts *options.Options) error {
			return hetzner.NewEngine(opts).Start(cmd.Context())
		})
}

func NewStopCmd() *cobra.Command {
	return newMachineCommand("stop", "Remove the server and keep the data volume",
		func(cmd *cobra.Command, opts *options.Options) error {
			return hetzner.StopMachine(cmd.Context(), opts)
		})
}

func NewStatusCmd() *cobra.Command {
	return newMachineCommand("status", "Print the machine status",
		func(cmd *cobra.Command, opts *options.Options) error {
			status, err := hetzner.NewEngine(opts).Status(cmd.Context())
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(os.Stdout, status)
			return err
		})
}

func NewDescribeCmd() *cobra.Command {
	return newMachineCommand("describe", "Describe the server",
		func(cmd *cobra.Command, opts *options.Options) error {
			server, err := hetzner.NewDriver(opts).Server(cmd.Context())
			if err != nil {
				return err
			}
			if server == nil {
				_, err = fmt.Fprint(os.Stdout, client.DescriptionNotFound)
				return err
			}
			out, err := json.MarshalIndent(server, "", "  ")
			if err != nil {
				return fmt.Errorf("marshal server description: %w", err)
			}
			_, err = os.Stdout.Write(out)
			return err
		})
}

func NewLeftoversCmd() *cobra.Command {
	cmd := newCommand("leftovers", "List every server and volume made by Devsy",
		func(cmd *cobra.Command, opts *options.Options) error {
			return hetzner.NewEngine(opts).Leftovers(cmd.Context(), os.Stdout)
		})
	cmd.Hidden = true
	return cmd
}

func NewCommandCmd() *cobra.Command {
	return newMachineCommand("command", "Run a command on the machine",
		func(cmd *cobra.Command, opts *options.Options) error {
			command := os.Getenv("COMMAND")
			if command == "" {
				return errors.New("command environment variable is missing")
			}
			key, err := ssh.GetPrivateKeyRawBase(opts.MachineFolder)
			if err != nil {
				return fmt.Errorf("load private key: %w", err)
			}
			server, err := hetzner.NewDriver(opts).Server(cmd.Context())
			if err != nil {
				return err
			}
			if server == nil || server.PublicNet.IPv4.IP == nil {
				return errors.New("the machine has no running server")
			}
			address := net.JoinHostPort(server.PublicNet.IPv4.IP.String(), "22")
			sshClient, err := ssh.NewSSHClient(hetzner.Username, address, key)
			if err != nil {
				return fmt.Errorf("create ssh client: %w", err)
			}
			defer func() { _ = sshClient.Close() }()
			return ssh.Run(cmd.Context(), ssh.RunOptions{
				Client:  sshClient,
				Command: command,
				Stdin:   os.Stdin,
				Stdout:  os.Stdout,
				Stderr:  os.Stderr,
			})
		})
}
