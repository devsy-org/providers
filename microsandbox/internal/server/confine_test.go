package server

import (
	"context"
	"path/filepath"
	"slices"

	"github.com/devsy-org/devsy/runtime-sdk/runtimev1"
	"github.com/devsy-org/providers/microsandbox/internal/msb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	testPort    = 3128
	captureCall = "capture"
	discardCall = "discard"
)

func (s *runtimeSuite) createForConfine() string {
	s.client.prepared = &msb.PreparedImage{}
	_, err := s.runtime.RunImage(context.Background(), s.request)
	s.Require().NoError(err)
	s.client.info = &msb.Info{Name: sandboxName(testWorkspace), Running: true}
	s.client.calls = nil
	return filepath.Join(s.T().TempDir(), "proxy.sock")
}

func (s *runtimeSuite) confine(socket string) error {
	_, err := s.runtime.Confine(context.Background(), &runtimev1.ConfineRequest{
		WorkspaceId: testWorkspace, HostSocket: socket, Port: testPort,
	})
	return err
}

func (s *runtimeSuite) lifecycleCalls() []string {
	return slices.DeleteFunc(slices.Clone(s.client.calls), func(call string) bool {
		return call == findCall || call == versionCall
	})
}

func (s *runtimeSuite) TestConfineKeepsTheDiskAndCutsTheNetwork() {
	socket := s.createForConfine()

	s.Require().NoError(s.confine(socket))

	s.Equal([]string{stopCall, captureCall, "remove", "create"}, s.lifecycleCalls())
	s.Equal(&msb.Vsock{Socket: socket, Port: testPort}, s.client.created.Vsock)
	s.Equal(sandboxName(testWorkspace)+"-disk-1", s.client.created.Snapshot)

	s.client.info = &msb.Info{Running: true}
	s.client.calls = nil
	s.Require().NoError(s.confine(socket))
	s.Empty(s.lifecycleCalls())

	_, err := s.runtime.Release(context.Background(),
		&runtimev1.ReleaseRequest{WorkspaceId: testWorkspace})
	s.Require().NoError(err)
	s.Nil(s.client.created.Vsock)
	s.Equal(sandboxName(testWorkspace)+"-disk-2", s.client.created.Snapshot)

	s.client.info = &msb.Info{Running: true}
	s.Require().NoError(s.confine(socket))
	s.Equal(sandboxName(testWorkspace)+"-disk-3", s.client.created.Snapshot)
}

func (s *runtimeSuite) TestDeleteRemovesDiskCopiesNewestFirstAndRetries() {
	socket := s.createForConfine()
	s.Require().NoError(s.confine(socket))
	s.client.info = &msb.Info{Running: true}
	s.Require().NoError(s.confine(socket + "2"))
	name := sandboxName(testWorkspace)
	remove := func() error {
		_, err := s.runtime.Delete(context.Background(),
			&runtimev1.DeleteRequest{WorkspaceId: testWorkspace})
		return err
	}
	s.client.info = &msb.Info{}
	s.client.fail = discardCall

	s.Require().Error(remove())
	s.client.fail, s.client.discarded = "", nil
	s.Require().NoError(remove())

	s.Equal([]string{name + "-disk-2", name + "-disk-1"}, s.client.discarded)
}

func (s *runtimeSuite) TestConfineKeepsTheSandboxWhenTheDiskCannotBeCaptured() {
	socket := s.createForConfine()
	s.client.fail = captureCall

	s.Require().Error(s.confine(socket))

	s.Equal([]string{stopCall, captureCall, "start"}, s.lifecycleCalls())
	s.True(s.client.info.Running)
}

func (s *runtimeSuite) TestConfineRefusesSandboxesItCannotRebuild() {
	s.client.info = &msb.Info{Running: true}
	err := s.confine(filepath.Join(s.T().TempDir(), "proxy.sock"))
	s.Equal(codes.FailedPrecondition, status.Code(err))

	s.Equal(codes.InvalidArgument, status.Code(s.confine("relative.sock")))
}
