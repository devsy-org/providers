package options

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	DefaultRegion      = "nbg1"
	DefaultMachineType = "cx33"
	DefaultDiskImage   = "docker-ce"
	DefaultDiskSize    = 30

	minDiskSize = 10
)

type Options struct {
	Token    string
	Endpoint string

	MachineID     string
	MachineFolder string

	Region      string
	MachineType string
	DiskImage   string
	DiskSize    int
}

func FromEnv() (*Options, error) {
	opts := &Options{
		Token:         firstSet("TOKEN", "HCLOUD_TOKEN"),
		Endpoint:      os.Getenv("HCLOUD_ENDPOINT"),
		MachineID:     os.Getenv("MACHINE_ID"),
		MachineFolder: os.Getenv("MACHINE_FOLDER"),
		Region:        orDefault(os.Getenv("REGION"), DefaultRegion),
		MachineType:   orDefault(os.Getenv("MACHINE_TYPE"), DefaultMachineType),
		DiskImage:     orDefault(os.Getenv("DISK_IMAGE"), DefaultDiskImage),
		DiskSize:      DefaultDiskSize,
	}
	if opts.Token == "" {
		return nil, errors.New("set the TOKEN option or HCLOUD_TOKEN to a Hetzner Cloud API token")
	}
	if value := os.Getenv("DISK_SIZE"); value != "" {
		size, err := strconv.Atoi(value)
		if err != nil || size < minDiskSize {
			return nil, fmt.Errorf(
				"DISK_SIZE must be a whole number of GB, at least %d, not %q", minDiskSize, value,
			)
		}
		opts.DiskSize = size
	}
	return opts, nil
}

func (o *Options) RequireMachine() error {
	if o.MachineID == "" {
		return errors.New("MACHINE_ID is missing from the environment")
	}
	return nil
}

func firstSet(names ...string) string {
	for _, name := range names {
		if value := os.Getenv(name); value != "" {
			return value
		}
	}
	return ""
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
