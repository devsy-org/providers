package machine

import (
	"context"
	"errors"
	"time"
)

type Status string

const (
	StatusRunning  Status = "Running"
	StatusStopped  Status = "Stopped"
	StatusBusy     Status = "Busy"
	StatusNotFound Status = "NotFound"
)

type State int

const (
	StateRunning State = iota + 1
	StateStopped
	StateStarting
	StateStopping
	StateDeleting
)

func (s State) String() string {
	switch s {
	case StateRunning:
		return "running"
	case StateStopped:
		return "stopped"
	case StateStarting:
		return "starting"
	case StateStopping:
		return "stopping"
	case StateDeleting:
		return "deleting"
	}
	return "unknown"
}

const KindInstance = "instance"

var (
	ErrNotFound          = errors.New("machine not found")
	ErrExists            = errors.New("a machine with this name already exists")
	ErrAmbiguous         = errors.New("cannot tell which of these belong to this machine")
	ErrCleanupIncomplete = errors.New(
		"cleanup did not finish, run delete for this machine to remove what is left",
	)
)

type Instance struct {
	ID      string
	State   State
	Created time.Time
	Attempt string
}

type Resource struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Attempt string `json:"-"`
}

type Owned struct {
	MachineID string    `json:"machineId"`
	ID        string    `json:"id"`
	State     string    `json:"state"`
	Created   time.Time `json:"created,omitzero"`
}

type Driver interface {
	Find(ctx context.Context) ([]Instance, error)
	Create(ctx context.Context, tx *Tx) error
	Start(ctx context.Context, instance Instance) error
	Stop(ctx context.Context, instance Instance) error
	Delete(ctx context.Context, instance Instance) error
}

type ResourceDeleter interface {
	DeleteResource(ctx context.Context, resource Resource) error
}

type StrayFinder interface {
	Strays(ctx context.Context) ([]Resource, error)
}

type Lister interface {
	List(ctx context.Context) ([]Owned, error)
}

type RetryClassifier interface {
	Retryable(err error) bool
}

type Timeouts struct {
	Create  time.Duration
	Start   time.Duration
	Stop    time.Duration
	Delete  time.Duration
	Cleanup time.Duration
}

func DefaultTimeouts() Timeouts {
	return Timeouts{
		Create:  10 * time.Minute,
		Start:   5 * time.Minute,
		Stop:    5 * time.Minute,
		Delete:  5 * time.Minute,
		Cleanup: 5 * time.Minute,
	}
}

func (t Timeouts) withDefaults() Timeouts {
	d := DefaultTimeouts()
	if t.Create <= 0 {
		t.Create = d.Create
	}
	if t.Start <= 0 {
		t.Start = d.Start
	}
	if t.Stop <= 0 {
		t.Stop = d.Stop
	}
	if t.Delete <= 0 {
		t.Delete = d.Delete
	}
	if t.Cleanup <= 0 {
		t.Cleanup = d.Cleanup
	}
	return t
}
