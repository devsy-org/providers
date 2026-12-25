# Harvester Provider for Devsy

Run [Devsy](https://github.com/devsy-org/devsy) workspaces on Linux virtual machines provisioned by [Harvester](https://harvesterhci.io/).

## Getting started

You need a Harvester kubeconfig, an imported Harvester image, and network access from the Devsy client to the VM over SSH. The Linux guest needs SSH, Docker, and an authorized public key. Install OpenSSH on the client. The provider downloads a pinned `kubectl` for the client platform.

Add the provider and configure its connection:

```sh
devsy provider add github.com/devsy-org/devsy-provider-harvester --use=false
devsy provider set harvester -o KUBECONFIG=/path/to/kubeconfig -o HARVESTER_NAMESPACE=default
```

Setting the options initializes the provider. In Devsy Desktop, reopen its options after setting the kubeconfig and image namespace, then select an imported, ready image. A new VM requires an image selection. Configure SSH access and a cloud-init source as needed, then start a workspace:

```sh
devsy workspace up . --provider harvester
```

The Harvester account needs access to the selected images, virtual machines, storage, and any configured networks or cloud-init templates.

## Configuration

Set options in Devsy Desktop or with `devsy provider set`. See [provider.yaml](provider.yaml) for all options and defaults. Important settings include:

| Option | Purpose |
| --- | --- |
| `KUBECONFIG` | Path to the Harvester kubeconfig on the client. |
| `HARVESTER_CONTEXT` | Optional kubeconfig context. |
| `HARVESTER_NAMESPACE` | Namespace for the VM. |
| `HARVESTER_IMAGE_NAMESPACE` | Namespace containing imported images. |
| `HARVESTER_NETWORK` | Existing VM network attachment reachable from the client. |
| `HARVESTER_CPU`, `HARVESTER_MEMORY`, `HARVESTER_DISK` | Resources for new VMs. |
| `HARVESTER_SSH_USER`, `HARVESTER_SSH_PUBLIC_KEY` | Guest SSH user and public key. |
| `HARVESTER_SSH_MODE`, `HARVESTER_SSH_KEY_PATH` | Who owns the SSH key, and the private key file in manual mode. |
| `HARVESTER_CONTAINER_RUNTIME` | `docker` (default) or `podman`. |
| `HARVESTER_KUBECTL_PATH` | Optional absolute path to a client-side kubectl executable. |

For a fresh cloud image, set `HARVESTER_CLOUD_INIT_PROFILE` to one of the bundled profiles. All need `HARVESTER_SSH_MODE=managed` or a `HARVESTER_SSH_PUBLIC_KEY`.

| Profile | Image | Runtime |
| --- | --- | --- |
| `ubuntu-24.04-docker-v1` | Ubuntu 24.04 | Docker with Buildx and Compose |
| `rocky-9-podman-v1` | Rocky Linux 9 | Rootful Podman, without Compose |
| `rocky-10-podman-compose-v1` | Rocky Linux 10 | Rootful Podman with Docker Compose v5.8.1 |

Alternatively, provide one complete cloud-init source through `HARVESTER_CLOUD_INIT_TEMPLATE`, `HARVESTER_USER_DATA_FILE`, or `HARVESTER_USER_DATA`. Custom sources must configure the guest SSH key and the container runtime. VM image, resource, network, and cloud-init changes apply to new VMs; existing VMs are not reconfigured.

KubeVirt accepts at most 2 KiB of inline user data. The provider compresses larger custom cloud-init with gzip, which cloud-init reads directly. `init` and `create` fail before a disk is made if the result is still over 2 KiB.

The provider waits for the guest IP, SSH and the container runtime for 90 seconds with custom cloud-init and 15 minutes with a bundled profile. For a slow first boot, raise it:

```sh
devsy provider set harvester -o HARVESTER_GUEST_READY_TIMEOUT=30m
```

## SSH keys

In `manual` mode, the default, the client uses your SSH configuration, `HARVESTER_SSH_KEY_PATH` and `HARVESTER_SSH_FLAGS`. Quote values that contain spaces in the flags, for example `-i "C:\Users\A B\.ssh\key"`.

In `managed` mode the provider generates an Ed25519 key for each new VM under `devsy-harvester/keys` in your user configuration directory, and records its fingerprint on the VM. The key stays on the computer that created the VM and is not part of a Devsy export. It is removed after deletion of the VM and its disks is confirmed. If an earlier delete stopped partway, the unused key can stay behind. A custom cloud-init source must contain `{{HARVESTER_SSH_PUBLIC_KEY}}` where the public key belongs.

## Podman

The Rocky profile installs Podman and a `/usr/local/bin/devsy-podman` wrapper that runs it through passwordless `sudo`. It also turns off SELinux labelling for containers so that workspace files stay readable, and searches only `docker.io` for unqualified image names. To use Podman with your own cloud-init, set `HARVESTER_CONTAINER_RUNTIME=podman` and provide the same wrapper.

`rocky-9-podman-v1` remains the Compose-free Rocky 9 profile. The opt-in `rocky-10-podman-compose-v1` profile requires a Rocky 10 cloud image with cloud-init and uses the same `dnf` bootstrap pattern. Its bootstrap checks the guest is Rocky 10, installs Podman and `qemu-guest-agent`, downloads the maintained Docker Compose v5.8.1 standalone CLI for x86_64 or aarch64, and verifies its pinned upstream SHA-256 before installing it. Other guest architectures fail bootstrap. The profile checks `devsy-podman compose` with no arguments and `devsy-podman compose version --short` through the sudo wrapper, and checks the rootful Podman API over its guest-local Unix socket. Provider readiness reports a specific error when Compose is missing, its version command is incompatible, or the API socket is unavailable. It does not install a Docker daemon.

Select the new profile only for a fresh Rocky 10 VM:

```sh
devsy provider set harvester \
  -o HARVESTER_CLOUD_INIT_PROFILE=rocky-10-podman-compose-v1 \
  -o HARVESTER_CONTAINER_RUNTIME=podman
```

The Rocky 10 profile enables `podman.socket` at `/run/podman/podman.sock` inside the guest. The provider does not mount this socket into workspaces. A trusted workspace that needs Docker API access to launch sibling containers can opt in with this devcontainer configuration:

```json
{
  "mounts": [
    "source=/run/podman/podman.sock,target=/var/run/docker.sock,type=bind"
  ],
  "containerEnv": {
    "DOCKER_HOST": "unix:///var/run/docker.sock"
  }
}
```

A service started this way is created by the guest's Podman engine, so relative bind mounts such as `..:/workspace` resolve to paths inside the workspace container, not to the checkout on the VM. To share the checkout, pass its VM path into the workspace and use it in the Compose file. In `devcontainer.json`:

```json
{
  "containerEnv": {
    "HOST_WORKSPACE": "${localWorkspaceFolder}"
  }
}
```

In the Compose file:

```yaml
    volumes:
      - ${HOST_WORKSPACE:-..}:/workspace
```

Start the service with the workspace's own Compose project name (`docker compose -p <project> up -d <service>`) so that it joins the same project.

Access to this rootful socket grants control of the guest's Podman engine, so only add the mount for workspaces whose code you trust. This provides Docker API compatibility through Podman; it does not guarantee that every Docker API feature or workload works with Podman. The profile has not been tried on a real Harvester cluster, and Webtop behavior is untested. The guest has no buildx plugin, so Compose uses the classic builder and BuildKit-only build features (secrets, SSH, multi-platform and additional contexts) are not available.

The provider releases include helpers for Linux and macOS on amd64 and arm64, and Windows on amd64. Kubeconfig and SSH key paths refer to the client running Devsy.

Provider diagnostics are written to standard error. `DEVSY_LOG_LEVEL` selects `trace`, `debug`, `info`, `warn`, or `error` and defaults to `info`. `DEVSY_LOG_FORMAT` selects `json`, `text`, `plain`, `auto`, or `logfmt` and defaults to `json`. `plain` uses text output, and `auto` uses JSON. Values are case insensitive and must not have surrounding whitespace. Command output remains on standard output.

## Development

```sh
go test ./...
go vet ./...
go build ./cmd/harvester-provider
```

## License and attribution

The provider is distributed under the [MIT License](LICENSE) and was originally created by [Josh Yorko](https://github.com/joshyorko) in [devsy-provider-harvester](https://github.com/joshyorko/devsy-provider-harvester). The Harvester icon is from Harvester UI and is covered by the [third-party license](THIRD_PARTY_LICENSES.md).
