# Hetzner Provider for Devsy

Runs Devsy workspaces on [Hetzner Cloud](https://www.hetzner.com/cloud).

This is a best-effort provider. It is tested against a stand-in for the Hetzner
API, not yet against a real Hetzner account. Please
[report](https://github.com/devsy-org/providers/issues) what you find.

## Getting started

Create an API token with read and write access in the
[Hetzner Console](https://console.hetzner.cloud/) under Security, API tokens. Then:

```sh
devsy provider add hetzner
devsy provider use hetzner
devsy workspace up .
```

The provider takes the token from `HCLOUD_TOKEN` or `HETZNER_TOKEN`, or from the
`TOKEN` option.

## Options

| NAME         | REQUIRED | DESCRIPTION                                   | DEFAULT   |
| ------------ | -------- | --------------------------------------------- | --------- |
| TOKEN        | true     | Hetzner Cloud API token, read and write.      |           |
| REGION       | true     | Location: nbg1, fsn1, hel1, ash, hil or sin.  | nbg1      |
| DISK_SIZE    | false    | Data volume size in GB, at least 10.          | 30        |
| DISK_IMAGE   | false    | Server image.                                 | docker-ce |
| MACHINE_TYPE | false    | Server type.                                  | cx33      |

The `cx` and `cax` server types are not offered in every location. In `ash`, `hil`
and `sin`, use a `cpx` or `ccx` type, for example `-o MACHINE_TYPE=cpx32`.

```sh
devsy provider set-options -o MACHINE_TYPE=cax21
```

## What it creates and what you pay for

Each machine is a server with a public IPv4 address, a data volume, and an SSH
key. Your files, Docker images and containers are on the data volume.

Hetzner charges for a server even when it is powered off, so `stop` (and the
inactivity timeout) **removes the server and keeps the volume**. `start` makes a
new server on the same volume. Anything you installed on the server outside the
volume is gone after a stop, and the server gets a new IP address. While a
machine is stopped you pay for the volume only. `delete` removes everything.

The API token is passed to the server so that it can remove itself after being
idle. Use a Hetzner project of its own if other things in your project must not
be reachable with that token.

## Coming from the DevPod Hetzner provider

This provider is new and does not adopt machines made by
[devpod-provider-hetzner](https://github.com/mrsimonemms/devpod-provider-hetzner).
Delete those with the tool that made them, after saving your work.

## Logging

The provider writes diagnostics to stderr as JSON by default. Set `DEVSY_LOG_LEVEL`
to `error`, `warn`, `info`, `debug`, or `trace`, and `DEVSY_LOG_FORMAT` to `json`,
`text`, `plain`, or `logfmt`.

## Development

```sh
go test ./...
```

`HCLOUD_ENDPOINT` points the provider at another API address, for testing.
