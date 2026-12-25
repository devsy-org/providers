package cmd

import (
	"strconv"

	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/digitalocean/pkg/digitalocean"
	"github.com/devsy-org/providers/digitalocean/pkg/options"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/digitalocean/godo"
)

func newEngine(opts *options.Options) *machine.Engine {
	diskSize, _ := strconv.ParseInt(opts.DiskSize, 10, 64)
	return &machine.Engine{
		Driver: &digitalocean.Driver{
			API:        digitalocean.NewDigitalOcean(opts.Token).API(),
			Name:       opts.MachineID,
			Region:     opts.Region,
			DiskSizeGB: diskSize,
			Request: func() (*godo.DropletCreateRequest, error) {
				return buildInstance(opts)
			},
		},
		MachineID: opts.MachineID,
		Folder:    opts.MachineFolder,
		Logf:      log.Debugf,
	}
}
