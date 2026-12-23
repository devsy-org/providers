package main

import "errors"

const (
	runtimeDocker = "docker"
	runtimePodman = "podman"

	profileUbuntuDocker = "ubuntu-24.04-docker-v1"
	profileRockyPodman  = "rocky-9-podman-v1"

	runtimeAnnotation = "devsy.sh/container-runtime"
	podmanPath        = "/usr/local/bin/devsy-podman"

	exitBootstrapFailed = 42
	exitPodmanMissing   = 43
	exitPodmanFailing   = 44
	exitSSHFailed       = 255

	inlineUserDataLimit = 2048
)

var (
	errPodmanMissing = errors.New("podman is not ready: the guest has no executable " + podmanPath)
	errPodmanFailing = errors.New("podman is not ready: '" + podmanPath + " info' failed; check that Podman is installed and the SSH user has passwordless sudo")
)

func containerRuntime(c config) (string, error) {
	switch c.ContainerRuntime {
	case "", runtimeDocker, runtimePodman:
	default:
		return "", errors.New("HARVESTER_CONTAINER_RUNTIME must be docker or podman")
	}
	switch {
	case c.CloudInitProfile == profileRockyPodman:
		if c.ContainerRuntime == runtimeDocker {
			return "", errors.New(profileRockyPodman + " installs Podman; unset HARVESTER_CONTAINER_RUNTIME or set it to podman")
		}
		return runtimePodman, nil
	case c.CloudInitProfile == profileUbuntuDocker && c.ContainerRuntime == runtimePodman:
		return "", errors.New(profileUbuntuDocker + " installs Docker; use " + profileRockyPodman + " for Podman")
	case c.ContainerRuntime == runtimePodman:
		return runtimePodman, nil
	}
	return runtimeDocker, nil
}

func readinessProbe(c config) string {
	probe := "command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1"
	bootstrap := "cloud-init status --wait >/dev/null 2>&1 || exit 42; "
	tools := " && systemctl is-active --quiet qemu-guest-agent && docker compose version >/dev/null 2>&1 && docker buildx version >/dev/null 2>&1"
	if c.ContainerRuntime == runtimePodman {
		probe = "test -x " + podmanPath + " || exit 43; " + podmanPath + " info >/dev/null 2>&1 || exit 44"
		bootstrap = "cloud-init status --wait >/dev/null 2>&1; [ $? -ne 1 ] || exit 42; "
		tools = "; systemctl is-active --quiet qemu-guest-agent"
	}
	if c.CloudInitProfile != "" {
		return bootstrap + probe + tools
	}
	return probe
}
