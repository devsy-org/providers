package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func isolateUserDirs(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("APPDATA", filepath.Join(dir, "config"))
	return dir
}

func managedConfig() config {
	return config{Namespace: "default", VMName: "machine-1", SSHMode: sshModeManaged, SSHUser: "ubuntu", SSHPort: "22"}
}

func TestSplitFlags(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"-i ~/.ssh/key -o IdentityFile=%d/.ssh/key", []string{"-i", "~/.ssh/key", "-o", "IdentityFile=%d/.ssh/key"}},
		{`-i "C:\Users\A B\.ssh\key"`, []string{"-i", `C:\Users\A B\.ssh\key`}},
		{`-o ProxyCommand="ssh -W %h:%p jump"`, []string{"-o", "ProxyCommand=ssh -W %h:%p jump"}},
		{`-o 'ProxyJump=a b' -v`, []string{"-o", "ProxyJump=a b", "-v"}},
		{`-i C:\Users\O'Brien\key`, []string{"-i", `C:\Users\O'Brien\key`}},
		{`-i"/a b/key"`, []string{"-i/a b/key"}},
	} {
		got, err := splitFlags(tc.in)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("splitFlags(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
	if _, err := splitFlags(`-i "unfinished`); err == nil {
		t.Fatal("unterminated quote accepted")
	}
}

func TestManualModeKeepsHomeRelativeIdentityFlags(t *testing.T) {
	isolateUserDirs(t)
	for _, flags := range []string{"-i ~/.ssh/key", "-o IdentityFile=~/.ssh/key", "-i %d/.ssh/key"} {
		c := config{SSHFlags: flags, SSHUser: "ubuntu", SSHPort: "22"}
		if err := validateSSH(c); err != nil {
			t.Fatalf("%q: %v", flags, err)
		}
		args := sshExecCommand(c, "host", "alias", "true").Args
		if !strings.Contains(strings.Join(args, " "), flags) || slices.Contains(args, "IdentitiesOnly=yes") {
			t.Fatalf("%q: %q", flags, args)
		}
	}
}

func TestSSHKeyPathExpandsHome(t *testing.T) {
	home := isolateUserDirs(t)
	got, err := vmKeyPath(config{SSHKeyPath: "~/.ssh/key"}, "")
	if err != nil || got != filepath.Join(home, ".ssh", "key") {
		t.Fatalf("vmKeyPath = %q, %v", got, err)
	}
}

func TestManagedKeyLifecycle(t *testing.T) {
	isolateUserDirs(t)
	c := managedConfig()
	key, err := newManagedKey(c)
	if err != nil {
		t.Fatal(err)
	}
	other, err := newManagedKey(c)
	if err != nil || other.Path == key.Path || !validPublicKey(key.PublicKey) {
		t.Fatalf("each VM needs its own key: %+v %+v %v", key, other, err)
	}
	if info, err := os.Stat(key.Path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("key permissions: %v %v", info, err)
	}
	c.identityFile, err = vmKeyPath(c, key.Fingerprint)
	if err != nil || c.identityFile != key.Path {
		t.Fatalf("vmKeyPath = %q, %v", c.identityFile, err)
	}
	args := strings.Join(sshExecCommand(c, "host", "alias", "true").Args, " ")
	if !strings.Contains(args, "-i "+key.Path+" -o IdentitiesOnly=yes -o IdentityAgent=none") {
		t.Fatalf("managed identity not used: %s", args)
	}
	if err := removeManagedKey(c, key.Fingerprint); err != nil {
		t.Fatal(err)
	}
	if _, err := vmKeyPath(c, key.Fingerprint); err == nil || !strings.Contains(err.Error(), "not on this computer") {
		t.Fatalf("missing key error = %v", err)
	}
	if _, err := os.Stat(other.Path); err != nil {
		t.Fatalf("another VM's key was removed: %v", err)
	}
	if _, err := vmKeyPath(c, "SHA256:../../escape"); err == nil {
		t.Fatal("invalid fingerprint accepted")
	}
}

func TestBundledPodmanProfileSelectsPodmanReadiness(t *testing.T) {
	for _, tc := range []struct{ profile, ready string }{
		{profileRockyPodman, "SSH and Podman are ready"},
		{profileRockyCompose, "SSH and Podman and Compose are ready"},
	} {
		t.Run(tc.profile, func(t *testing.T) {
			exe := lifecycleFixture(t)
			t.Setenv("HARVESTER_USER_DATA", "")
			t.Setenv("HARVESTER_CLOUD_INIT_PROFILE", tc.profile)
			t.Setenv("HARVESTER_SSH_MODE", sshModeManaged)
			t.Setenv("HARVESTER_VM_NAME", "machine-1")
			t.Setenv("HARVESTER_TEST_VM_PHASE", "Running")
			_, stderr, err := runLifecycleFixture(t, exe, "create")
			if err != nil || !strings.Contains(stderr, tc.ready) {
				t.Fatalf("create: %v %s", err, stderr)
			}
		})
	}
}

func TestManagedModeCustomCloudInit(t *testing.T) {
	c := managedConfig()
	c.SSHPublicKey = "ssh-ed25519 AAAA"
	c.UserData = "#cloud-config\nssh_authorized_keys: [\"{{HARVESTER_SSH_PUBLIC_KEY}}\"]\n"
	data, err := cloudInitUserData(c)
	if err != nil || !strings.Contains(data, "ssh-ed25519 AAAA") || strings.Contains(data, publicKeyMarker) {
		t.Fatalf("marker not replaced: %q %v", data, err)
	}
	c.UserData = "#cloud-config\n"
	if _, err := cloudInitUserData(c); err == nil {
		t.Fatal("custom cloud-init without the marker accepted")
	}
	c.UserData = ""
	if err := checkGuestConfig(managedConfig()); err != nil {
		t.Fatal(err)
	}
	c = managedConfig()
	c.SSHPublicKey = "ssh-ed25519 AAAA"
	if err := validateSSH(c); err == nil {
		t.Fatal("managed mode accepted a supplied public key")
	}
}

func TestContainerRuntimeSelection(t *testing.T) {
	for _, tc := range []struct {
		runtime, profile, want string
	}{
		{"", "", runtimeDocker},
		{"", profileUbuntuDocker, runtimeDocker},
		{"", profileRockyPodman, runtimePodman},
		{"", profileRockyCompose, runtimePodman},
		{"podman", "", runtimePodman},
		{"docker", profileRockyPodman, ""},
		{"docker", profileRockyCompose, ""},
		{"podman", profileUbuntuDocker, ""},
		{"nerdctl", "", ""},
	} {
		got, err := containerRuntime(config{ContainerRuntime: tc.runtime, CloudInitProfile: tc.profile})
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("containerRuntime(%q, %q) = %q, %v", tc.runtime, tc.profile, got, err)
		}
	}
}

func TestRockyComposeReadinessChecksRootfulAPIAndDevsyComposeCommands(t *testing.T) {
	probe := readinessProbe(config{
		CloudInitProfile: profileRockyCompose,
		ContainerRuntime: runtimePodman,
	})
	for _, check := range []string{
		"sudo -n test -S /run/podman/podman.sock",
		"sudo -n /usr/bin/podman --remote --url " + composeSocket + " info",
		podmanPath + " compose >/dev/null",
		podmanPath + " compose version --short",
	} {
		if !strings.Contains(probe, check) {
			t.Errorf("Rocky Compose readiness is missing %q: %s", check, probe)
		}
	}
	for _, tc := range []struct {
		code int
		want error
	}{
		{exitPodmanAPIFailing, errPodmanAPIFailing},
		{exitComposeMissing, errComposeMissing},
		{exitComposeFailing, errComposeFailing},
	} {
		lifecycleFixture(t)
		t.Setenv("HARVESTER_TEST_SSH_EXIT_CODE", strconv.Itoa(tc.code))
		c := config{
			SSHPort: "22", SSHUser: "ubuntu",
			CloudInitProfile: profileRockyCompose, ContainerRuntime: runtimePodman,
		}
		err := probeGuest(context.Background(), c, "192.0.2.10")
		if !errors.Is(err, tc.want) {
			t.Errorf("probe exit %d = %v, want %v", tc.code, err, tc.want)
		}
	}
}

func TestRockyProfileRendersWithinKubeVirtLimit(t *testing.T) {
	for _, profile := range []string{profileRockyPodman, profileRockyCompose} {
		t.Run(profile, func(t *testing.T) {
			isolateUserDirs(t)
			c := managedConfig()
			c.CloudInitProfile, c.VMName = profile, strings.Repeat("a", 63)
			key, err := temporaryPublicKey()
			if err != nil {
				t.Fatal(err)
			}
			c.SSHPublicKey = key
			data, err := renderBundledProfile(c)
			if err != nil || !strings.Contains(data, podmanPath) || !strings.Contains(data, key) {
				t.Fatalf("rocky profile: %v %s", err, data)
			}
		})
	}
}
