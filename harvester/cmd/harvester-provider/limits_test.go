package main

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/base64"
	"io"
	"strings"
	"testing"
	"time"
)

func TestLargeCustomCloudInitIsCompressed(t *testing.T) {
	data := "#cloud-config\n" + strings.Repeat("# filler line\n", 300)
	c := load()
	c.UserData, c.VMName = data, "vm"
	if got, err := cloudInitUserData(c); err != nil || got != data {
		t.Fatalf("cloudInitUserData: %v", err)
	}
	vm, err := buildVMManifest(c, imageInfo{Format: "qcow2"})
	if err != nil {
		t.Fatal(err)
	}
	volumes := vm.Spec.Template.Spec.Volumes
	compressed, err := base64.StdEncoding.DecodeString(
		volumes[len(volumes)-1].CloudInitNoCloud["userDataBase64"],
	)
	if err != nil || len(compressed) == 0 || len(compressed) > inlineUserDataLimit {
		t.Fatalf("compressed %d bytes: %v", len(compressed), err)
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	if decoded, err := io.ReadAll(reader); err != nil || string(decoded) != data {
		t.Fatalf("round trip: %v", err)
	}
}

func TestCloudInitTooLargeWhenCompressedFails(t *testing.T) {
	random := make([]byte, 4096)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	_, err := cloudInitUserData(
		config{UserData: "#cloud-config\n# " + base64.StdEncoding.EncodeToString(random)},
	)
	if err == nil || !strings.Contains(err.Error(), "2 KiB") {
		t.Fatalf("err = %v", err)
	}
}

func TestGuestReadyTimeoutOverride(t *testing.T) {
	for value, want := range map[string]time.Duration{"": 90 * time.Second, "5m": 5 * time.Minute, "300s": 5 * time.Minute, "1s": time.Second, "1h": time.Hour} {
		if got := guestReadyTimeout(config{GuestReadyTimeout: value}); got != want {
			t.Errorf("%q = %s, want %s", value, got, want)
		}
	}
	for _, value := range []string{"300", "0", "-1m", "999ms", "2h", "soon"} {
		if err := apply(
			config{GuestReadyTimeout: value},
		); err == nil ||
			!strings.Contains(err.Error(), "HARVESTER_GUEST_READY_TIMEOUT") {
			t.Errorf("apply %q = %v", value, err)
		}
		if err := checkGuestConfig(config{GuestReadyTimeout: value}); err == nil {
			t.Errorf("init accepted %q", value)
		}
	}
}

func TestOversizedGeneratedCloudInitFailsBeforeProvisioning(t *testing.T) {
	exe := lifecycleFixture(t)
	random := make([]byte, 4096)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HARVESTER_USER_DATA", "")
	comment := base64.StdEncoding.EncodeToString(random)
	t.Setenv("HARVESTER_SSH_PUBLIC_KEY", syntheticPublicKey()+" "+comment)
	_, stderr, err := runLifecycleFixture(t, exe, "create")
	if err == nil || !strings.Contains(stderr, "2 KiB") ||
		strings.Contains(stderr, "Provisioning root disk") {
		t.Fatalf("create: %v %s", err, stderr)
	}
}
