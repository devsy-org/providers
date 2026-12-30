# Devsy providers

Source for the external [Devsy](https://github.com/devsy-org/devsy) providers. Each directory is its own Go module with its own version.

| Provider | Releases |
| --- | --- |
| [aws](./aws) | [devsy-provider-aws](https://github.com/devsy-org/devsy-provider-aws/releases) |
| [azure](./azure) | [devsy-provider-azure](https://github.com/devsy-org/devsy-provider-azure/releases) |
| [civo](./civo) | [devsy-provider-civo](https://github.com/devsy-org/devsy-provider-civo/releases) |
| [digitalocean](./digitalocean) | [devsy-provider-digitalocean](https://github.com/devsy-org/devsy-provider-digitalocean/releases) |
| [docker-sandbox](./docker-sandbox) | [devsy-provider-docker-sandbox](https://github.com/devsy-org/devsy-provider-docker-sandbox/releases) |
| [dockerless](./dockerless) | [devsy-provider-dockerless](https://github.com/devsy-org/devsy-provider-dockerless/releases) |
| [ecs](./ecs) | [devsy-provider-ecs](https://github.com/devsy-org/devsy-provider-ecs/releases) |
| [gcloud](./gcloud) | [devsy-provider-gcloud](https://github.com/devsy-org/devsy-provider-gcloud/releases) |
| [harvester](./harvester) | [devsy-provider-harvester](https://github.com/devsy-org/devsy-provider-harvester/releases) |
| [hetzner](./hetzner) | [devsy-provider-hetzner](https://github.com/devsy-org/devsy-provider-hetzner/releases) |
| [incus](./incus) | [devsy-provider-incus](https://github.com/devsy-org/devsy-provider-incus/releases) |
| [kubernetes](./kubernetes) | [devsy-provider-kubernetes](https://github.com/devsy-org/devsy-provider-kubernetes/releases) |
| [lima](./lima) | [devsy-provider-lima](https://github.com/devsy-org/devsy-provider-lima/releases) |
| [microsandbox](./microsandbox) | [devsy-provider-microsandbox](https://github.com/devsy-org/devsy-provider-microsandbox/releases) |
| [orbstack](./orbstack) | [devsy-provider-orbstack](https://github.com/devsy-org/devsy-provider-orbstack/releases) |
| [ssh](./ssh) | [devsy-provider-ssh](https://github.com/devsy-org/devsy-provider-ssh/releases) |
| [terraform](./terraform) | [devsy-provider-terraform](https://github.com/devsy-org/devsy-provider-terraform/releases) |

Install a provider the same way as before, for example `devsy provider add aws`.

To add a provider, see [CONTRIBUTING.md](./CONTRIBUTING.md#adding-a-provider).

## Provider index

[providers.json](./providers.json) lists each provider and the repository whose releases hold its `provider.yaml`. Devsy reads it to find providers. The template command in CONTRIBUTING.md adds the entry.

## Releases

Merging a `feat:` or `fix:` commit that touches a provider opens a release pull request for that provider. The release workflow merges it once `CI Success` passes, waiting up to an hour. If it fails or times out, re-run the failed CI jobs on the pull request, then re-run the `merge` job. When it merges, the binaries and `provider.yaml` are published to the provider's `devsy-provider-<name>` repository, which is where Devsy looks for installs and updates.
