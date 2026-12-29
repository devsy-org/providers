//go:build !windows

package cmd

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/devsy-org/devsy/pkg/log"
)

func TestCommandsLogConnectionHint(t *testing.T) {
	t.Cleanup(func() { log.Init(log.Config{}) })
	refusedSSHEnvironment(t)
	for _, name := range []string{"init", "command"} {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			remove := log.AddSink(&output)
			defer remove()
			root := BuildRoot()
			root.SetArgs([]string{name})
			err := root.Execute()
			if !errors.Is(err, syscall.ECONNREFUSED) {
				t.Fatalf("lost cause: %v", err)
			}
			var record struct{ Level, Msg, Code, Hint string }
			if err := json.Unmarshal(output.Bytes(), &record); err != nil {
				t.Fatalf("want one record, got %q: %v", output.String(), err)
			}
			if record.Level != testErrorLevel || record.Code != "ssh_unreachable" ||
				record.Hint == "" || !strings.Contains(record.Msg, record.Hint) {
				t.Fatalf("unexpected record: %s", output.String())
			}
		})
	}
}

func refusedSSHEnvironment(t *testing.T) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err := errors.Join(err, listener.Close()); err != nil {
		t.Fatal(err)
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	identity, stub := filepath.Join(dir, "key"), filepath.Join(dir, "ssh")
	script := "#!/bin/sh\nprintf '%s\\n' 'hostname " + host + "' 'user fixture' 'port " + port +
		"' 'identityfile " + identity + "'\n"
	// #nosec G306 -- Controlled SSH configuration stub must be executable.
	if err := errors.Join(
		os.WriteFile(
			identity,
			pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw}),
			0o600,
		),
		os.WriteFile(stub, []byte(script), 0o700),
	); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	for key, value := range map[string]string{
		"DOCKER_PATH": "docker", "AGENT_PATH": "/tmp/devsy", "HOST": host, "PORT": port,
		"EXTRA_FLAGS": "", "USE_BUILTIN_SSH": "true", "COMMAND": "true",
		logLevelEnv: testInfoLevel, logFormatEnv: "",
	} {
		t.Setenv(key, value)
	}
}
