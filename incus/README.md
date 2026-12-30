# Devsy on Incus

Run a Docker dev container inside a local Incus system container or VM on Linux. The provider uses the Incus CLI to transfer the Devsy binary and run commands as root inside the guest. It does not start an SSH server or assign a static address.

Use a configured Incus server and client, a trusted profile with a disk and network, and access to the image server and package mirrors. Check access with `incus list local:`. Treat Incus administrative access like root access. Only run trusted projects and profiles. A system container shares the host kernel. The provider sets security.privileged=false, enables nesting and intercepts mknod and setxattr for Docker. Choose a VM for a separate kernel. VMs require KVM and a guest with the Incus agent.

## Getting started

~~~sh
devsy provider add incus
devsy workspace up . --provider incus
~~~

The guest needs a shell and systemd. Devsy installs Docker there if it is missing. For repeated starts you can use an image with Docker preinstalled. Set options before creating the workspace, for example `devsy provider add incus -o INCUS_TYPE=vm` on a fresh installation.

| Option | Meaning | Default |
| --- | --- | --- |
| INCUS_IMAGE | Image alias or fingerprint | images:ubuntu/24.04 |
| INCUS_PROJECT | Existing local project | default |
| INCUS_PROFILE | Existing guest profile | default |
| INCUS_TYPE | container or vm | container |
| INACTIVITY_TIMEOUT | Idle time before the guest powers off | 10m |

Keep the machine folder and project selection until deletion. Instances have names beginning with devsy- and a user.devsy.machine config key. If the local machine record is lost or the instance was replaced, the provider refuses to operate on it. Inspect it in Incus before deciding how to recover it.

Stopping gives the guest 60 seconds to shut down cleanly. Save your work before stopping. On slow nested VM hosts, allow several minutes for the Incus guest agent to start.

## Development

Run `go test -race ./...` in this module. See [provider development](../CONTRIBUTING.md) for local builds.
