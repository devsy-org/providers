package server

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/devsy-org/devsy/runtime-sdk/runtimev1"
	"github.com/devsy-org/providers/microsandbox/internal/msb"
	"google.golang.org/grpc/codes"
)

const restoreTimeout = 5 * time.Minute

// Confine replaces the sandbox with one that keeps its disk and has no network
// except a vsock port that reaches the given host socket.
func (r *Runtime) Confine(
	ctx context.Context,
	req *runtimev1.ConfineRequest,
) (*runtimev1.ConfineResponse, error) {
	if !filepath.IsAbs(req.GetHostSocket()) || req.GetPort() == 0 {
		return nil, invalidArgument("an absolute host_socket and a port are required")
	}
	wanted := &msb.Vsock{Socket: req.GetHostSocket(), Port: req.GetPort()}
	if err := r.setVsock(ctx, req.GetWorkspaceId(), wanted); err != nil {
		return nil, err
	}
	return &runtimev1.ConfineResponse{}, nil
}

// Release gives a confined sandbox its configured network again.
func (r *Runtime) Release(
	ctx context.Context,
	req *runtimev1.ReleaseRequest,
) (*runtimev1.ReleaseResponse, error) {
	if err := r.setVsock(ctx, req.GetWorkspaceId(), nil); err != nil {
		return nil, err
	}
	return &runtimev1.ReleaseResponse{}, nil
}

func (r *Runtime) setVsock(ctx context.Context, id string, wanted *msb.Vsock) error {
	if err := r.acquire(ctx); err != nil {
		return err
	}
	defer r.release()
	info, err := r.find(ctx, id)
	if err != nil {
		return err
	}
	if info == nil {
		return missingWorkspace()
	}
	info.Name = sandboxName(id)
	return r.applyVsock(ctx, info, wanted)
}

func (r *Runtime) applyVsock(
	ctx context.Context,
	info *msb.Info,
	wanted *msb.Vsock,
) error {
	name := info.Name
	current, known, err := r.specs.load(name)
	if err != nil {
		return backendError(ctx, err)
	}
	if known && sameVsock(current.Vsock, wanted) {
		if info.Running {
			return nil
		}
		return backendError(ctx, r.client.Start(ctx, name))
	}
	if err := replaceable(current, known); err != nil {
		return err
	}
	next := current
	next.Vsock = wanted
	return backendError(ctx, r.replace(ctx, info, current, next))
}

func replaceable(spec msb.Spec, known bool) error {
	reason := ""
	switch {
	case !known:
		reason = "this sandbox was created by an older provider; rerun with --recreate"
	case spec.Ephemeral:
		reason = "an ephemeral sandbox keeps its disk in memory and cannot be limited"
	default:
		return nil
	}
	return runtimeError(codes.FailedPrecondition,
		runtimev1.RuntimeErrorCode_RUNTIME_ERROR_CODE_FAILED_PRECONDITION, reason)
}

func (r *Runtime) replace(
	ctx context.Context,
	info *msb.Info,
	current, next msb.Spec,
) error {
	name := info.Name
	if info.Running {
		if err := r.client.Stop(ctx, name); err != nil {
			return err
		}
	}
	group, err := r.capture(ctx, name, current)
	if err != nil {
		return errors.Join(err, r.client.Start(ctx, name))
	}
	history := append(slices.Clone(current.History), group)
	if err := r.client.Remove(ctx, name); err != nil {
		return errors.Join(err, r.client.Start(ctx, name))
	}
	next.Snapshot, next.History = group, history
	current.Snapshot, current.History = group, history
	if err := r.client.Create(ctx, name, next); err != nil {
		return errors.Join(err, r.restore(ctx, name, current))
	}
	return r.specs.save(name, next)
}

// capture writes the disk into a new group and records it at once, so it is
// removed with the sandbox whatever happens next. A group is never removed
// while the sandbox lives, because later ones depend on it.
func (r *Runtime) capture(ctx context.Context, name string, current msb.Spec) (string, error) {
	group := name + "-disk-" + strconv.Itoa(len(current.History)+1)
	if err := r.client.Capture(ctx, group, name); err != nil {
		return "", err
	}
	current.History = append(slices.Clone(current.History), group)
	return group, r.specs.save(name, current)
}

func (r *Runtime) restore(ctx context.Context, name string, spec msb.Spec) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), restoreTimeout)
	defer cancel()
	if err := r.client.Create(ctx, name, spec); err != nil {
		return fmt.Errorf(
			"restore the sandbox (its disk is kept in snapshot group %s): %w", spec.Snapshot, err)
	}
	return r.specs.save(name, spec)
}

func (r *Runtime) forget(ctx context.Context, name string) error {
	spec, known, err := r.specs.load(name)
	if err != nil || !known {
		return backendError(ctx, errors.Join(err, r.specs.remove(name)))
	}
	if left, err := r.discard(ctx, spec.History); err != nil {
		spec.History = left
		return backendError(ctx, errors.Join(err, r.specs.save(name, spec)))
	}
	return backendError(ctx, r.specs.remove(name))
}

// discard removes snapshot groups newest first and returns those still there.
func (r *Runtime) discard(ctx context.Context, history []string) ([]string, error) {
	for i, group := range slices.Backward(history) {
		if err := r.client.Discard(ctx, group); err != nil {
			return history[:i+1], err
		}
	}
	return nil, nil
}

func sameVsock(a, b *msb.Vsock) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
