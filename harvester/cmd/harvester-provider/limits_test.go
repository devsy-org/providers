package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"io"
	"math/rand/v2"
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
	compressed, err := base64.StdEncoding.DecodeString(volumes[len(volumes)-1].CloudInitNoCloud["userDataBase64"])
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
	for i := range random {
		random[i] = byte(rand.IntN(256))
	}
	_, err := cloudInitUserData(config{UserData: "#cloud-config\n# " + base64.StdEncoding.EncodeToString(random)})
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
		if err := apply(config{GuestReadyTimeout: value}); err == nil || !strings.Contains(err.Error(), "HARVESTER_GUEST_READY_TIMEOUT") {
			t.Errorf("apply %q = %v", value, err)
		}
		if err := checkGuestConfig(config{GuestReadyTimeout: value}); err == nil {
			t.Errorf("init accepted %q", value)
		}
	}
}
