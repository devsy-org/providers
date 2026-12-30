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
| INCUS_CPUS | Positive whole CPU count | Inherit from Incus |
| INCUS_MEMORY_GIB | Positive whole GiB of memory | Inherit from Incus |
| INACTIVITY_TIMEOUT | Idle time before the guest powers off | 10m |

## Check setup

Provider initialization checks that `incus` is on `PATH`, the local daemon responds, the project allows listing instances, and the configured profile is readable. It does not fetch the image or start a guest. To check the defaults yourself, run:

```sh
incus info local:
incus project show local:default
incus --project=default list local:
incus --project=default profile show local:default
```

Use your configured project and profile names in place of `default`. These checks do not guarantee image availability, a working guest network or enough resources to boot a VM.

## System container host requirements

Docker inside a system container depends on the host. Two setups are known to fail with the default `INCUS_TYPE=container`:

- **Incus 6.0 LTS older than 6.0.6, or a monthly release older than 6.19.** With a current runc, the dev container does not start and reports `open sysctl net.ipv4.ip_unprivileged_port_start file: reopen fd 8: permission denied`. Ubuntu 24.04 ships Incus 6.0.0 and fails this way. The same host passed with Incus 6.0.7. See the [Incus fix](https://github.com/lxc/incus/pull/2624) and the [upstream Incus packages](https://github.com/zabbly/incus).
- **Ubuntu 26.04 hosts.** The host AppArmor profiles for `hostname` and `unix-chkpwd` also apply inside the dev container. Setup commands fail with `su: Authentication failure`, and `hostname` cannot load its libraries.

On an affected host, use a VM instead, on a fresh installation with `devsy provider add incus -o INCUS_TYPE=vm`. A VM has its own kernel, so these host restrictions do not reach the dev container. Devsy does not turn off AppArmor, and doing so weakens the host.

## Choose a machine size

Use `devsy provider profile list incus` to see the Devsy profiles. For a new guest, `small` sets 2 CPUs and 4 GiB, `medium` sets 4 CPUs and 8 GiB, and `large` sets 8 CPUs and 16 GiB. Choose a size your server can provide. For example, to give a small workspace an extra 2 GiB:

```sh
devsy workspace up . --provider incus --machine-profile small --provider-option INCUS_MEMORY_GIB=6
```

These limits apply to the outer guest, including Docker and all its containers. They do not edit the server's `INCUS_PROFILE` or resize existing machines. Without a size or individual overrides, Incus supplies its usual limits.

## Recovery

Keep the machine folder and project selection until deletion. Instances have names beginning with devsy- and a user.devsy.machine config key. If the local machine record is lost or the instance was replaced, the provider refuses to operate on it. Inspect it in Incus before deciding how to recover it.

Stopping gives the guest 120 seconds to shut down cleanly. Save your work before stopping. Devsy does not force the guest off if a stop times out.

On slow nested VM hosts, allow several minutes for the Incus guest agent to start. Devsy waits for `sysinit.target` before copying the helper so that boot cleanup cannot remove the transfer in progress. When resuming a guest, Devsy also waits up to two minutes for an enabled `docker.service` to become active, within the overall start deadline. It does not enable or start a disabled service.

If you retry after a failure, Devsy checks the services again even if Incus reports the guest as running. To inspect them, substitute your configured `INCUS_PROJECT` and guest name in `incus --project=<project> exec local:<instance> -- systemctl status sysinit.target docker.service`.

## Development

Run `go test -race ./...` in this module. See [provider development](../CONTRIBUTING.md) for local builds.
