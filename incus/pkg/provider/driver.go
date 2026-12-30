package provider

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/lib/machine"
)

const (
	cpuOption    = "INCUS_CPUS"
	memoryOption = "INCUS_MEMORY_GIB"
	attemptKey   = "user.devsy.attempt"
	machineKey   = "user.devsy.machine"
	vm           = "vm"
)

type driver struct {
	id, folder, name string
}

func newDriver(id, folder string) *driver {
	digest := sha256.Sum256([]byte(id))
	return &driver{id: id, folder: folder, name: fmt.Sprintf("devsy-%x", digest[:12])}
}

func NewEngine(machineID, folder string) (*machine.Engine, error) {
	return &machine.Engine{
		Driver: newDriver(machineID, folder), MachineID: machineID, Folder: folder,
		Logf: log.Debugf, Warnf: log.Warnf,
		Timeouts: machine.Timeouts{Start: 10 * time.Minute},
	}, nil
}

func incus(ctx context.Context, args ...string) *exec.Cmd {
	flags := []string{"--quiet", "--project=" + os.Getenv("INCUS_PROJECT")}
	//nolint:gosec // Fixed client; the guest command follows the exec argument separator.
	return exec.CommandContext(ctx, "incus", append(flags, args...)...)
}

type checkStep struct {
	args    []string
	message string
}

func Check(ctx context.Context) error {
	if _, err := exec.LookPath("incus"); err != nil {
		return errors.New("install the Incus CLI and put incus on PATH")
	}
	project := os.Getenv("INCUS_PROJECT")
	profile := cmp.Or(os.Getenv("INCUS_PROFILE"), "default")
	steps := []checkStep{
		{
			[]string{"info", "local:"},
			"cannot reach local Incus; check the daemon with incus info local:",
		},
		{
			[]string{"list", "local:", "--format=csv", "-c", "n"},
			"cannot list instances; check INCUS_PROJECT access",
		},
		{
			[]string{"profile", "show", "local:" + profile},
			"cannot read INCUS_PROFILE in the selected Incus project",
		},
	}
	if project != "" {
		steps = slices.Insert(steps, 1, checkStep{
			[]string{"project", "show", "local:" + project},
			"cannot read INCUS_PROJECT on the local Incus server",
		})
	}
	for _, step := range steps {
		if err := incus(ctx, step.args...).Run(); err != nil {
			return errors.Join(errors.New(step.message), ctx.Err())
		}
	}
	return nil
}

func Command(ctx context.Context) error {
	d := newDriver(os.Getenv("MACHINE_ID"), os.Getenv("MACHINE_FOLDER"))
	command := os.Getenv("COMMAND")
	if d.id == "" || d.folder == "" || command == "" {
		return errors.New("MACHINE_ID, MACHINE_FOLDER and COMMAND must be set")
	}
	instances, err := d.Find(ctx)
	if err != nil {
		return err
	}
	if len(instances) == 0 {
		return machine.ErrNotFound
	}
	cmd := incus(ctx, "exec", "-T", "local:"+d.name, "--", "sh", "-c", command)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func (*driver) MarksAttempts() {}

type instance struct {
	Name   string            `json:"name"`
	Status string            `json:"status"`
	Config map[string]string `json:"config"`
}

func (d *driver) Find(ctx context.Context) ([]machine.Instance, error) {
	journal, err := machine.LoadJournal(d.folder)
	if err != nil {
		return nil, err
	}
	data, err := incus(ctx, "list", "local:", d.name, "--format=json").Output()
	if err != nil {
		return nil, err
	}
	var entries []instance
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.Name != d.name {
			continue
		}
		if !entry.ownedBy(d.id, journal.Attempt) {
			return nil, fmt.Errorf("incus instance %s: %w", d.name, machine.ErrNotMine)
		}
		state, err := stateOf(entry.Status)
		if err != nil {
			return nil, err
		}
		return []machine.Instance{{ID: d.name, State: state, Attempt: journal.Attempt}}, nil
	}
	return nil, nil
}

func (entry instance) ownedBy(id, attempt string) bool {
	return attempt != "" && entry.Config[attemptKey] == attempt && entry.Config[machineKey] == id
}

func stateOf(status string) (machine.State, error) {
	switch status {
	case "Running":
		return machine.StateRunning, nil
	case "Stopped", "Frozen", "Error":
		return machine.StateStopped, nil
	case "Starting":
		return machine.StateStarting, nil
	case "Stopping", "Freezing":
		return machine.StateStopping, nil
	default:
		return 0, fmt.Errorf("unexpected Incus state %q", status)
	}
}

func launchArgs(d *driver, attempt string) ([]string, error) {
	image := os.Getenv("INCUS_IMAGE")
	if image == "" || strings.HasPrefix(image, "-") {
		return nil, errors.New("INCUS_IMAGE must be an image alias or fingerprint")
	}
	args := []string{
		"launch", image, "local:" + d.name,
		"-c", machineKey + "=" + d.id, "-c", attemptKey + "=" + attempt,
	}
	switch os.Getenv("INCUS_TYPE") {
	case "container":
		args = append(args, "-c", "security.privileged=false", "-c", "security.nesting=true",
			"-c", "security.syscalls.intercept.mknod=true",
			"-c", "security.syscalls.intercept.setxattr=true")
	case vm:
		args = append(args, "--vm")
	default:
		return nil, errors.New("INCUS_TYPE must be container or vm")
	}
	if profile := os.Getenv("INCUS_PROFILE"); profile != "" {
		args = append(args, "--profile="+profile)
	}
	return withLimits(args)
}

func withLimits(args []string) ([]string, error) {
	for _, limit := range []struct{ option, key, unit string }{
		{cpuOption, "limits.cpu", ""},
		{memoryOption, "limits.memory", "GiB"},
	} {
		value := os.Getenv(limit.option)
		if value == "" {
			continue
		}
		n, err := strconv.ParseUint(value, 10, 32)
		if err != nil || n == 0 {
			return nil, fmt.Errorf("%s must be a positive whole number", limit.option)
		}
		args = append(args, "-c", limit.key+"="+strconv.FormatUint(n, 10)+limit.unit)
	}
	return args, nil
}

func (d *driver) Create(ctx context.Context, tx *machine.Tx) error {
	args, err := launchArgs(d, tx.Attempt())
	if err != nil {
		return err
	}
	if _, err := incus(ctx, args...).Output(); err != nil {
		return err
	}
	if err := tx.Record(machine.Resource{Kind: machine.KindInstance, ID: d.name}); err != nil {
		return err
	}
	return d.waitForGuest(ctx)
}

func (*driver) Start(ctx context.Context, inst machine.Instance) error {
	_, err := incus(ctx, "start", "local:"+inst.ID).Output()
	return err
}

func (d *driver) WaitForResume(ctx context.Context, _ machine.Instance) error {
	if err := d.waitForGuest(ctx); err != nil {
		return err
	}
	spec := machine.WaitSpec{What: "Docker in the resumed Incus guest", Timeout: 2 * time.Minute}
	return machine.Wait(ctx, spec, d.dockerReady)
}

func (*driver) Stop(ctx context.Context, inst machine.Instance) error {
	_, err := incus(ctx, "stop", "local:"+inst.ID, "--timeout=120").Output()
	return err
}

func (d *driver) Delete(ctx context.Context, inst machine.Instance) error {
	current, err := d.Find(ctx)
	if err != nil || len(current) == 0 {
		return err
	}
	if inst.ID != d.name || inst.Attempt != current[0].Attempt {
		return machine.ErrNotMine
	}
	_, err = incus(ctx, "delete", "--force", "local:"+d.name).Output()
	return err
}

func (d *driver) dockerReady(ctx context.Context) (bool, error) {
	const inspect = `if [ ! -S /run/systemd/private ]; then echo starting; exit 0; fi
exec systemctl show docker.service -p UnitFileState -p ActiveState`
	data, err := incus(ctx, "exec", "-T", "local:"+d.name, "--", "sh", "-c", inspect).Output()
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	if err != nil {
		return false, fmt.Errorf("inspect Docker service in Incus guest: %w", err)
	}
	fields := strings.Fields(string(data))
	if slices.Contains(fields, "starting") {
		return false, nil
	}
	if !slices.Contains(fields, "UnitFileState=enabled") {
		return true, nil
	}
	if slices.Contains(fields, "ActiveState=failed") {
		return false, fmt.Errorf("guest %s failed to start Docker; check docker.service", d.name)
	}
	return slices.Contains(fields, "ActiveState=active"), nil
}

func (d *driver) waitForGuest(ctx context.Context) error {
	spec := machine.WaitSpec{What: "Incus guest system initialization", Timeout: 9 * time.Minute}
	return machine.Wait(ctx, spec, func(ctx context.Context) (bool, error) {
		err := incus(ctx, "exec", "-T", "local:"+d.name, "--",
			"systemctl", "is-active", "--quiet", "sysinit.target").Run()
		if _, ok := errors.AsType[*exec.ExitError](err); ok {
			return false, nil
		}
		return err == nil, err
	})
}
