package ssh

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"syscall"
	"testing"

	cryptossh "golang.org/x/crypto/ssh"
)

func TestBuiltinRefusedDialThroughInit(t *testing.T) {
	provider := configTestProvider(t, "127.0.0.1:22", "")
	cause := &net.OpError{
		Op:  "dial",
		Net: "tcp",
		Err: os.NewSyscallError("connect", syscall.ECONNREFUSED),
	}
	err := checkRemotePlatform(func(script string, _ io.Writer) error {
		return provider.execBuiltinWithDial(context.Background(), script, Streams{},
			func(context.Context, string, string) (net.Conn, error) { return nil, cause })
	})
	requireConnectionCode(t, err, CodeUnreachable)
	if !errors.Is(err, syscall.ECONNREFUSED) {
		t.Fatalf("lost dial cause: %v", err)
	}
	want := "check remote /bin/sh and SSH connection: dial SSH: " + cause.Error()
	if err.Error() != want {
		t.Fatalf("error = %q, want %q", err, want)
	}
}

func TestBuiltinHandshakeClassification(t *testing.T) {
	rejecting := &cryptossh.ServerConfig{
		PublicKeyCallback: func(
			cryptossh.ConnMetadata,
			cryptossh.PublicKey,
		) (*cryptossh.Permissions, error) {
			return nil, errors.New("fixture rejects the key")
		},
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	requireNoError(t, err)
	hostKey, err := cryptossh.NewSignerFromKey(key)
	requireNoError(t, err)
	rejecting.AddHostKey(hostKey)
	limited := *rejecting
	limited.MaxAuthTries = 1
	for _, tc := range []struct {
		name  string
		serve func(net.Conn)
		code  string
	}{
		{
			"rejected key",
			func(conn net.Conn) { _, _, _, _ = cryptossh.NewServerConn(conn, rejecting) },
			CodeAuthFailed,
		},
		{
			"authentication attempt limit",
			func(conn net.Conn) { _, _, _, _ = cryptossh.NewServerConn(conn, &limited) },
			CodeAuthFailed,
		},
		{
			"not an SSH server",
			func(conn net.Conn) { _, _ = conn.Write([]byte("HTTP/1.1 400 Bad Request\r\n\r\n")) },
			CodeUnreachable,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			provider := configTestProvider(t, serveOnce(t, tc.serve), "")
			err := Command(context.Background(), provider, "true", Streams{})
			requireConnectionCode(t, err, tc.code)
		})
	}
}

func TestBuiltinRemoteExitIsNotClassified(t *testing.T) {
	provider := builtinTestProvider(
		t,
		func(channel cryptossh.Channel, requests <-chan *cryptossh.Request) {
			defer func() { _ = channel.Close() }()
			request := <-requests
			_ = request.Reply(true, nil)
			_, _ = channel.SendRequest(
				"exit-status",
				false,
				cryptossh.Marshal(struct{ Status uint32 }{1}),
			)
		},
	)
	requireUnclassified(t, Command(context.Background(), provider, "false", Streams{}))
}

func serveOnce(t *testing.T, serve func(net.Conn)) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	requireNoError(t, err)
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		serve(conn)
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		<-done
	})
	return listener.Addr().String()
}

func requireConnectionCode(t *testing.T, err error, code string) {
	t.Helper()
	connection, ok := errors.AsType[*ConnectionError](err)
	if !ok || connection.Code != code || connection.Hint == "" {
		t.Fatalf("classification = %+v, want %s: %v", connection, code, err)
	}
}

func requireUnclassified(t *testing.T, err error) {
	t.Helper()
	if _, ok := errors.AsType[*ConnectionError](err); ok || err == nil {
		t.Fatalf("want an unclassified failure: %v", err)
	}
}
