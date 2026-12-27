package main

import "errors"

const (
	runtimeDocker = "docker"
	runtimePodman = "podman"

	profileUbuntuDocker = "ubuntu-24.04-docker-v1"
	profileRockyPodman  = "rocky-9-podman-v1"
	profileRockyCompose = "rocky-10-podman-compose-v1"

	runtimeAnnotation = "devsy.sh/container-runtime"
	podmanPath        = "/usr/local/bin/devsy-podman"
	composeSocket     = "unix:///run/podman/podman.sock"

	exitBootstrapFailed  = 42
	exitPodmanMissing    = 43
	exitPodmanFailing    = 44
	exitComposeMissing   = 45
	exitComposeFailing   = 46
	exitPodmanAPIFailing = 47
	exitSSHFailed        = 255

	inlineUserDataLimit = 2048
	formatQcow2         = "qcow2"
)

var (
	errPodmanMissing = errors.New("podman is not ready: the guest has no executable " + podmanPath)
	errPodmanFailing = errors.New("podman is not ready: '" + podmanPath +
		" info' failed; check that Podman is installed and the SSH user has passwordless sudo")
	errComposeMissing = errors.New("compose is not ready: the Rocky 10 profile requires " +
		"its checksum-verified Docker Compose v5.8.1 provider and a working '" + podmanPath + " compose' command")
	errComposeFailing = errors.New("compose is incompatible: '" + podmanPath +
		" compose version --short' failed; inspect guest cloud-init output for the provider check")
	errPodmanAPIFailing = errors.New("rootful Podman API is not ready at " + composeSocket +
		"; check podman.socket in the guest")
)

func containerRuntime(c config) (string, error) {
	switch c.ContainerRuntime {
	case "", runtimeDocker, runtimePodman:
	default:
		return "", errors.New("HARVESTER_CONTAINER_RUNTIME must be docker or podman")
	}
	switch {
	case c.CloudInitProfile == profileRockyPodman || c.CloudInitProfile == profileRockyCompose:
		if c.ContainerRuntime == runtimeDocker {
			return "", errors.New(c.CloudInitProfile +
				" installs Podman; unset HARVESTER_CONTAINER_RUNTIME or set it to podman")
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
		bootstrap = "sudo -n cloud-init status --wait >/dev/null 2>&1; [ $? -ne 1 ] || exit 42; "
		tools = "; systemctl is-active --quiet qemu-guest-agent"
	}
	if c.CloudInitProfile == profileRockyCompose {
		probe += "; sudo -n test -S /run/podman/podman.sock && sudo -n /usr/bin/podman --remote --url " +
			composeSocket + " info >/dev/null 2>&1 || exit 47"
		probe += "; test -x /usr/local/bin/docker-compose && " + podmanPath + " compose >/dev/null 2>&1 || exit 45"
		probe += "; compose_version=$(" + podmanPath + " compose version --short 2>/dev/null) || exit 46; " +
			"printf '%s\\n' \"$compose_version\" | grep -Eq '[0-9]+\\.[0-9]+\\.[0-9]+' || exit 46"
	}
	if c.CloudInitProfile != "" {
		return bootstrap + probe + tools
	}
	return probe
}
